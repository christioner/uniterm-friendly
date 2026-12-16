<!--
  ActiveX RDP tab (ported from the v1.9.4 fork engine). Hosts the Microsoft
  RDP control (mstscax) as a native child window of the main frame, exactly
  covering the .rdp-area placeholder. Resizing the area renegotiates the
  remote desktop resolution live (native mstsc behaviour) - the capability
  the IronRDP WASM path lacks. All native-window bookkeeping (position sync,
  overlay hide/restore with snapshot freeze, fullscreen) is self-contained.
-->
<template>
  <div class="rdp-tab-content">
    <div v-if="status === 'connecting'" class="rdp-overlay">
      <el-icon class="is-loading" :size="'2rem'"><Loader /></el-icon>
      <p>{{ t('rdp.connecting', { host: config?.host || '...' }) }}</p>
    </div>

    <div v-else-if="status === 'error'" class="rdp-overlay">
      <p class="rdp-error-text">{{ t('rdp.error') }}</p>
      <p v-if="errorMessage" class="rdp-error-detail">{{ errorMessage }}</p>
      <el-button type="primary" @click="reconnect">{{ t('rdp.retry') }}</el-button>
    </div>

    <div v-else-if="status === 'disconnected'" class="rdp-overlay">
      <p>{{ t('rdp.disconnected') }}</p>
      <el-button type="primary" @click="reconnect">{{ t('rdp.reconnect') }}</el-button>
    </div>

    <!-- Connected: placeholder div overlaid by the native RDP child window -->
    <div
      ref="areaRef"
      v-show="status === 'connected'"
      class="rdp-area"
      :style="areaStyle"
    />

    <div v-if="status === 'connected'" class="rdp-statusbar">
      <span class="rdp-status-dot" />
      <span>{{ t('rdp.connected') }}</span>
      <span class="rdp-status-sep">|</span>
      <span>{{ config?.host }}:{{ config?.port || 3389 }}</span>
      <span class="rdp-status-sep">|</span>
      <span>{{ t('remoteDesktop.resolution') }}: {{ statusResolution }}</span>
      <span class="rdp-status-spacer" />
      <button class="rdp-fullscreen-btn" @click="enterFullScreen">{{ t('remoteDesktop.fullscreen') }}</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { Loader } from '@lucide/vue'
import { useI18n } from '../i18n'
import type { ConnectionConfig } from '../types/session'
import {
  CreateSession, CloseSession, RDPHide, RDPShow, RDPSetPosition,
  RDPSetFullScreen, RDPSnapshot, RDPInvalidate,
} from '../../bindings/github.com/ys-ll/uniterm/app'
import { backendErrorText } from '../utils/backendError'
import { Events } from '@wailsio/runtime'
import { usePanelStore } from '../stores/panelStore'

const { t } = useI18n()
const panelStore = usePanelStore()

const props = defineProps<{
  panelId: string
  config: ConnectionConfig | null
  sessionId: string | null
}>()

const status = ref<'connecting' | 'connected' | 'disconnected' | 'error'>('connecting')
const currentSessionId = ref<string | null>(props.sessionId)
const errorMessage = ref('')
const areaRef = ref<HTMLElement | null>(null)
const areaStyle = ref<Record<string, string>>({})

const statusResolution = computed(() => {
  const w = props.config?.rdpFixedWidth
  const h = props.config?.rdpFixedHeight
  if (w === -1 || h === -1) return t('remoteDesktop.fullscreen')
  if (w === -2 || h === -2) return t('rdp.resAdaptive')
  if (w && h) return w + '\u00d7' + h
  return '800\u00d7600'
})

const CONNECT_TIMEOUT = 30000
let connectTimer: ReturnType<typeof setTimeout> | null = null

function clearConnectTimer() {
  if (connectTimer !== null) { clearTimeout(connectTimer); connectTimer = null }
}

async function connect() {
  if (!props.config) return
  status.value = 'connecting'
  errorMessage.value = ''
  clearConnectTimer()
  connectTimer = setTimeout(() => {
    if (status.value === 'connecting') {
      errorMessage.value = t('rdp.timeout')
      status.value = 'error'
      if (currentSessionId.value) { try { CloseSession(currentSessionId.value) } catch (_) {} }
    }
  }, CONNECT_TIMEOUT)
  try {
    const info = await CreateSession('rdp', { ...props.config })
    currentSessionId.value = info.id
    panelStore.bindSession(props.panelId, info.id)
  } catch (e) {
    clearConnectTimer()
    errorMessage.value = backendErrorText(e)
    status.value = 'error'
  }
}

async function reconnect() {
  clearConnectTimer()
  if (currentSessionId.value) {
    try { await CloseSession(currentSessionId.value) } catch (_) {}
    currentSessionId.value = null
  }
  await connect()
}

// ── Native window placement ──

let rdpFullScreen = false
let overlayHidden = false

function syncPosition() {
  if (overlayHidden || rdpFullScreen) return
  const area = areaRef.value
  const sid = currentSessionId.value
  if (!area || !sid) return
  const rect = area.getBoundingClientRect()
  if (rect.width <= 0 || rect.height <= 0) return
  const dpr = window.devicePixelRatio || 1
  const aw = Math.round(rect.width * dpr)
  const ah = Math.round(rect.height * dpr)
  const fw = props.config?.rdpFixedWidth ?? 0
  const fh = props.config?.rdpFixedHeight ?? 0
  let x = Math.round(rect.left * dpr)
  let y = Math.round(rect.top * dpr)
  let w = aw
  let h = ah
  if (fw > 0 && fh > 0) {
    // Fixed desktop size: keep the control at its native size centered in
    // the area. Resizing it would renegotiate the session and silently
    // turn "fixed" into adaptive, so placement must not stretch it.
    w = fw
    h = fh
    x += Math.max(0, Math.round((aw - fw) / 2))
    y += Math.max(0, Math.round((ah - fh) / 2))
  }
  try {
    RDPSetPosition(sid, x, y, w, h)
  } catch (_) {}
}

let resizeRaf: ReturnType<typeof setTimeout> | null = null
function scheduleSync() {
  if (resizeRaf !== null) clearTimeout(resizeRaf)
  resizeRaf = setTimeout(() => { resizeRaf = null; syncPosition() }, 150)
}

let resizeObserver: ResizeObserver | null = null

// ── Overlay (dialog/menu) hide & restore with snapshot freeze ──

function hasOverlay(): boolean {
  const sels = ['.el-overlay', '[role=\"menu\"]', '.el-select-dropdown', '.el-picker-panel']
  for (const sel of sels) {
    for (const el of Array.from(document.querySelectorAll(sel)) as HTMLElement[]) {
      if (el.offsetHeight > 0) return true
    }
  }
  return false
}

let overlayObserver: MutationObserver | null = null
let overlayCheckTimer: ReturnType<typeof setTimeout> | null = null

function checkOverlay() {
  const over = hasOverlay()
  if (over === overlayHidden) return
  const sid = currentSessionId.value
  if (!sid || status.value !== 'connected') return
  overlayHidden = over
  if (over) {
    // Freeze the last frame as the area background, then tuck the native
    // window under the webview so dialogs/menus are not occluded.
    RDPSnapshot(sid).then((b64: string) => {
      if (b64) areaStyle.value = { backgroundImage: 'url(data:image/png;base64,' + b64 + ')', backgroundSize: '100% 100%' }
    }).catch(() => {})
    try { RDPHide(sid) } catch (_) {}
  } else {
    try { RDPShow(sid) } catch (_) {}
    nextTick(() => syncPosition())
    try { RDPInvalidate(sid) } catch (_) {}
    if (overlayCheckTimer !== null) clearTimeout(overlayCheckTimer)
    overlayCheckTimer = setTimeout(() => { areaStyle.value = {}; overlayCheckTimer = null }, 400)
  }
}

// ── Fullscreen ──

async function enterFullScreen() {
  const sid = currentSessionId.value
  if (!sid) return
  rdpFullScreen = true
  try { await RDPSetFullScreen(sid, true) } catch (_) { rdpFullScreen = false }
}

// ── Events ──

let unsubStatus: (() => void) | null = null
let unsubFsExit: (() => void) | null = null

function onReconnectEvent(e: Event) {
  const panelId = (e as CustomEvent)?.detail?.panelId
  if (panelId && panelId === props.panelId) reconnect()
}

onMounted(() => {
  if (props.sessionId) currentSessionId.value = props.sessionId
  if (currentSessionId.value) {
    // Re-attaching to a live session (tab switch back).
    status.value = 'connected'
    nextTick(() => {
      try { RDPShow(currentSessionId.value!) } catch (_) {}
      syncPosition()
    })
  } else {
    connect()
  }

  unsubStatus = Events.On('session:status', (ev: any) => {
    const data = ev.data
    if (data.id !== currentSessionId.value) return
    switch (data.status) {
      case 'connected': {
        const fresh = status.value === 'connecting'
        clearConnectTimer()
        status.value = 'connected'
        errorMessage.value = ''
        nextTick(() => {
          syncPosition()
          if (fresh && (props.config?.rdpFixedWidth === -1 || props.config?.rdpFixedHeight === -1)) {
            enterFullScreen()
          }
        })
        break
      }
      case 'disconnected':
        clearConnectTimer()
        if (status.value !== 'error') status.value = 'disconnected'
        if (currentSessionId.value) { try { RDPHide(currentSessionId.value) } catch (_) {} }
        break
      case 'error':
        clearConnectTimer()
        status.value = 'error'
        errorMessage.value = backendErrorText(data.errorMessage || '')
        if (currentSessionId.value) { try { RDPHide(currentSessionId.value) } catch (_) {} }
        break
    }
  })

  unsubFsExit = Events.On('rdp:fullscreen-exit', (ev: any) => {
    if (ev.data !== currentSessionId.value) return
    rdpFullScreen = false
    nextTick(() => syncPosition())
  })

  window.addEventListener('panel:reconnect', onReconnectEvent)

  if (areaRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => scheduleSync())
    resizeObserver.observe(areaRef.value)
  }
  window.addEventListener('resize', scheduleSync)

  overlayObserver = new MutationObserver(() => checkOverlay())
  overlayObserver.observe(document.body, { childList: true, subtree: true, attributes: true, attributeFilter: ['style', 'class'] })
})

onUnmounted(() => {
  unsubStatus?.()
  unsubFsExit?.()
  window.removeEventListener('panel:reconnect', onReconnectEvent)
  window.removeEventListener('resize', scheduleSync)
  resizeObserver?.disconnect()
  resizeObserver = null
  overlayObserver?.disconnect()
  overlayObserver = null
  if (resizeRaf !== null) { clearTimeout(resizeRaf); resizeRaf = null }
  // Tuck the native window away; the session itself stays alive so the tab
  // can be reactivated without reconnecting.
  if (currentSessionId.value) { try { RDPHide(currentSessionId.value) } catch (_) {} }
})

watch(() => props.sessionId, (newId) => {
  if (newId && !currentSessionId.value) currentSessionId.value = newId
})
</script>

<style scoped>
.rdp-tab-content {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  background: var(--bg-primary);
  position: relative;
}
.rdp-area {
  flex: 1;
  background-color: var(--bg-primary);
  background-repeat: no-repeat;
}
.rdp-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
  color: var(--text-muted);
  z-index: 10;
}
.rdp-error-text { color: var(--error); }
.rdp-error-detail { color: var(--text-muted); font-size: 0.8125rem; max-width: 30rem; text-align: center; word-break: break-word; }
.rdp-statusbar {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.25rem 0.75rem;
  background: var(--bg-elevated);
  color: var(--text-muted);
  font-size: 0.75rem;
  flex-shrink: 0;
}
.rdp-status-dot {
  width: 0.5rem; height: 0.5rem;
  border-radius: 50%;
  background: var(--success);
}
.rdp-status-sep { color: var(--text-disabled); }
.rdp-status-spacer { flex: 1; }
.rdp-fullscreen-btn {
  border: 1px solid var(--border-default);
  background: transparent;
  color: var(--text-muted);
  font-size: 0.75rem;
  padding: 1px 0.625rem;
  border-radius: var(--radius-sm);
  cursor: pointer;
}
.rdp-fullscreen-btn:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}
</style>
