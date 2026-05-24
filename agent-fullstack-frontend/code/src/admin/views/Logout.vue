<template>
  <div class="container py-5 text-center">
    <p class="text-muted">登出中...</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue';
import apiClient from '@/api/index';
import { useUserStore } from '@/store/user';

const userStore = useUserStore();

onMounted(async () => {
  try {
    await apiClient.post('/v1/auth/logout');
  } catch {
    // 無論 API 是否成功，皆清除本地 session
  } finally {
    userStore.clearAuth();
    window.location.href = '/login.html';
  }
});
</script>
