<template>
  <footer class="bg-dark text-white-50 py-3">
    <div class="container-fluid d-flex justify-content-between align-items-center">
      <span class="small">© 2026 Agent Fullstack</span>
      <button class="btn btn-outline-light btn-sm" :disabled="checking" @click="checkHealth">
        {{ checking ? '檢查中...' : '檢查後端狀態' }}
      </button>
    </div>
  </footer>

  <!-- Toast 容器，固定右下角 -->
  <div class="toast-container position-fixed top-0 end-0 p-3" style="z-index: 9999;">
    <div
      v-if="showToast"
      :class="`toast show d-flex align-items-center text-white border-0 bg-${toastType}`"
      role="alert"
    >
      <div class="toast-body fw-semibold">
        {{ toastMessage }}
      </div>
      <button
        type="button"
        class="btn-close btn-close-white me-2 ms-auto"
        @click="closeToast"
      ></button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import apiClient from '@/api/index';

const TOAST_DURATION = 4000;

const checking = ref(false);
const showToast = ref(false);
const toastMessage = ref('');
const toastType = ref<'success' | 'danger'>('success');
let toastTimer: ReturnType<typeof setTimeout> | null = null;

function openToast(type: 'success' | 'danger', message: string) {
  if (toastTimer) clearTimeout(toastTimer);
  toastType.value = type;
  toastMessage.value = message;
  showToast.value = true;
  toastTimer = setTimeout(closeToast, TOAST_DURATION);
}

function closeToast() {
  showToast.value = false;
  if (toastTimer) {
    clearTimeout(toastTimer);
    toastTimer = null;
  }
}

async function checkHealth() {
  checking.value = true;
  try {
    await apiClient.get('/v1/health');
    openToast('success', '✅ 後端狀態正常');
  } catch {
    openToast('danger', '❌ 後端無法連線');
  } finally {
    checking.value = false;
  }
}
</script>
