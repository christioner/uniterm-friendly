<template>
  <el-dialog
    append-to-body
    v-model="visible"
    :title="t('sync.historyTitle')"
    width="52rem"
    :close-on-click-modal="false"
    @open="handleOpen"
  >
    <div class="history-body">
      <p class="history-desc">{{ t('sync.historyDesc') }}</p>

      <el-empty
        v-if="!syncStore.versionsLoading && syncStore.versions.length === 0"
        :description="t('sync.historyNoVersions')"
      />

      <el-table
        v-else
        v-loading="syncStore.versionsLoading"
        :data="syncStore.versions"
        size="small"
        class="history-table"
      >
        <el-table-column :label="t('sync.historyTime')" :width="uiPx(170)">
          <template #default="{ row }">{{ formatTime(row.commitTime) }}</template>
        </el-table-column>
        <el-table-column :label="t('sync.historyVersion')" :width="uiPx(145)">
          <template #default="{ row }">
            <code class="version-hash">{{ row.shortHash }}</code>
            <el-tag v-if="row.isCurrent" size="small" type="success" class="current-tag">
              {{ t('sync.historyCurrent') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('sync.historyChangedFiles')" min-width="260">
          <template #default="{ row }">
            <div v-if="row.filesChanged?.length" class="file-tags">
              <el-tag v-for="file in row.filesChanged" :key="file" size="small" type="info">{{ file }}</el-tag>
            </div>
            <span v-else class="muted">{{ t('sync.historyNoFiles') }}</span>
            <div v-if="row.requiresOldPassword" class="old-password-hint">
              <el-tag size="small" type="warning">{{ t('sync.historyOldPassword') }}</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="t('common.actions')" :width="uiPx(120)" fixed="right">
          <template #default="{ row }">
            <el-button
              size="small"
              type="primary"
              :disabled="row.isCurrent || syncStore.syncing"
              :loading="restoringHash === row.hash"
              @click="handleRestore(row)"
            >
              {{ t('sync.historyRestore') }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-if="syncStore.nextVersionCursor" class="load-more">
        <el-button :loading="syncStore.versionsLoading" @click="syncStore.loadVersions(false)">
          {{ t('sync.historyLoadMore') }}
        </el-button>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessageBox } from 'element-plus'
import { useI18n } from '../i18n'
import { useSyncStore, type SyncVersion } from '../stores/syncStore'
import { msg } from '../services/message'
import { uiPx } from '../utils/uiScale'


const { t } = useI18n()
const syncStore = useSyncStore()
const restoringHash = ref('')

const visible = computed({
  get: () => syncStore.showHistory,
  set: (value: boolean) => { syncStore.showHistory = value },
})

function formatTime(time: string): string {
  if (!time) return '-'
  try {
    return new Date(time).toLocaleString()
  } catch {
    return time
  }
}

async function handleOpen() {
  syncStore.versions = []
  syncStore.nextVersionCursor = ''
  try {
    await syncStore.loadVersions(true)
  } catch (e: any) {
    msg.error(e?.message || String(e))
  }
}

async function handleRestore(version: SyncVersion) {
  let oldPassword = ''
  if (version.requiresOldPassword) {
    try {
      const prompt = await ElMessageBox.prompt(
        t('sync.historyOldPasswordPrompt'),
        t('sync.historyOldPasswordTitle'),
        {
          inputType: 'password',
          inputPlaceholder: t('sync.historyOldPasswordPlaceholder'),
          inputValidator: (value) => !!value || t('sync.historyOldPasswordRequired'),
          confirmButtonText: t('common.confirm'),
          cancelButtonText: t('common.cancel'),
        }
      )
      oldPassword = prompt.value || ''
    } catch {
      return
    }
  }

  try {
    await ElMessageBox.confirm(
      t('sync.historyRestoreConfirm'),
      t('sync.historyRestoreConfirmTitle'),
      {
        type: 'warning',
        confirmButtonText: t('sync.historyRestore'),
        cancelButtonText: t('common.cancel'),
      }
    )
  } catch {
    return
  }

  restoringHash.value = version.hash
  try {
    const result = await syncStore.restoreVersion(version.hash, oldPassword)
    if (!result) {
      msg.error(syncStore.lastResult || t('settings.syncFailed'))
      return
    }
    msg.success(result.message || t('sync.historyRestoreDone'))
    syncStore.showHistory = false
  } finally {
    restoringHash.value = ''
    oldPassword = ''
  }
}
</script>

<style scoped>
.history-body {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.history-desc {
  margin: 0;
  color: var(--el-text-color-secondary);
  font-size: 0.8125rem;
}

.history-table {
  width: 100%;
}

.version-hash {
  font-family: var(--font-mono, monospace);
  font-size: 0.75rem;
}

.current-tag {
  margin-left: 0.375rem;
}

.file-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem;
}

.old-password-hint {
  margin-top: 0.375rem;
}

.muted {
  color: var(--el-text-color-secondary);
}

.load-more {
  display: flex;
  justify-content: center;
  padding-top: 0.25rem;
}
</style>
