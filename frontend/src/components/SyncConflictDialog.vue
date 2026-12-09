<template>
  <el-dialog append-to-body
    v-model="visible"
    :title="isAttach ? t('sync.attachConflictTitle') : t('sync.conflictTitle')"
    width="32rem"
    :close-on-click-modal="false"
    @close="handleCancel"
  >
    <div class="conflict-body">
      <p>{{ isAttach ? t('sync.attachConflictDesc') : t('sync.conflictDesc') }}</p>
      <p v-if="isAttach" class="attach-warning">{{ t('sync.attachConflictRecommendRemote') }}</p>
      <div v-if="conflictFiles.length" class="conflict-files">
        <el-tag v-for="f in conflictFiles" :key="f" size="small" type="warning" class="file-tag">{{ f }}</el-tag>
      </div>
      <p class="auto-merge-note">{{ t('sync.conflictAutoMerge') }}</p>
      <div class="conflict-times">
        <div class="conflict-time">
          <span class="time-label">{{ t('sync.conflictLocal') }}</span>
          <span>{{ formatTime(syncStore.conflict?.localTime) }}</span>
        </div>
        <div class="conflict-time">
          <span class="time-label">{{ t('sync.conflictRemote') }}</span>
          <span>{{ formatTime(syncStore.conflict?.remoteTime) }}</span>
        </div>
      </div>

      <el-radio-group v-model="choice" class="conflict-choice">
        <el-radio value="remote">{{ t('sync.conflictUseRemote') }}</el-radio>
        <el-radio value="local"><span class="danger-text">{{ t('sync.conflictUseLocal') }}</span></el-radio>
      </el-radio-group>
    </div>

    <template #footer>
      <el-button @click="handleCancel">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="syncing" :disabled="!choice" @click="handleConfirm">
        {{ t('common.confirm') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { ElMessageBox } from 'element-plus'
import { useI18n } from '../i18n'
import { useSyncStore } from '../stores/syncStore'
import { msg } from '../services/message'

const { t } = useI18n()
const syncStore = useSyncStore()
const choice = ref<'local' | 'remote' | ''>('')
const syncing = ref(false)

const conflictFiles = computed(() => syncStore.conflict?.files ?? [])
const isAttach = computed(() => syncStore.conflict?.kind === 'attach')

watch(() => syncStore.conflict, (conflict) => {
  if (conflict) choice.value = ''
})

const visible = computed({
  get: () => syncStore.conflict !== null,
  set: (v) => { if (!v) syncStore.conflict = null },
})

function formatTime(timeStr?: string): string {
  if (!timeStr) return '-'
  try {
    const d = new Date(timeStr)
    return d.toLocaleString()
  } catch {
    return timeStr
  }
}

async function handleConfirm() {
  if (!choice.value) return

  if (isAttach.value && choice.value === 'local') {
    try {
      await ElMessageBox.confirm(
        t('sync.attachOverwriteConfirm'),
        t('sync.attachOverwriteTitle'),
        {
          type: 'warning',
          confirmButtonText: t('sync.attachOverwriteAction'),
          cancelButtonText: t('common.cancel'),
        }
      )
    } catch {
      return
    }
  }

  syncing.value = true
  try {
    const result = await syncStore.resolveConflict(choice.value === 'local')
    if (result) {
      msg.success(result.message || t('settings.syncSuccess'))
    } else {
      msg.error(syncStore.lastResult || t('settings.syncFailed'))
    }
  } finally {
    syncing.value = false
  }
}

function handleCancel() {
  syncStore.conflict = null
}
</script>

<style scoped>
.conflict-body {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.conflict-files {
  display: flex;
  flex-wrap: wrap;
  gap: 0.375rem;
}

.file-tag {
  font-family: monospace;
}

.auto-merge-note {
  margin: 0;
  font-size: 0.8125rem;
  color: var(--el-text-color-secondary);
}

.attach-warning {
  margin: 0;
  padding: 0.625rem 0.75rem;
  border-radius: 0.375rem;
  color: var(--el-color-warning-dark-2);
  background: var(--el-color-warning-light-9);
  font-size: 0.8125rem;
}

.danger-text {
  color: var(--el-color-danger);
}

.conflict-times {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.75rem;
  background: var(--el-fill-color-light);
  border-radius: 0.375rem;
  font-size: 0.8125rem;
}

.conflict-time {
  display: flex;
  gap: 0.5rem;
}

.time-label {
  font-weight: 500;
  min-width: 6.25rem;
}

.conflict-choice {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
}
</style>
