<template>
  <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
    <div class="container-fluid">
      <a class="navbar-brand" href="/">Agent Fullstack</a>
      <button
        class="navbar-toggler"
        type="button"
        data-bs-toggle="collapse"
        data-bs-target="#navbarContent"
      >
        <span class="navbar-toggler-icon"></span>
      </button>
      <div class="collapse navbar-collapse" id="navbarContent">
        <ul class="navbar-nav me-auto">
          <template v-if="mode === 'public'">
            <li class="nav-item">
              <a class="nav-link" href="/">首頁</a>
            </li>
            <li class="nav-item">
              <a class="nav-link" href="/login.html">登入</a>
            </li>
          </template>
          <template v-else>
            <li class="nav-item">
              <a class="nav-link" href="/admin.html">Dashboard</a>
            </li>
          </template>
        </ul>
        <ul class="navbar-nav ms-auto" v-if="mode === 'admin'">
          <li class="nav-item">
            <button class="btn btn-outline-light btn-sm" @click="handleLogout">登出</button>
          </li>
        </ul>
      </div>
    </div>
  </nav>
</template>

<script setup lang="ts">
import apiClient from '@/api/index';
import { useUserStore } from '@/store/user';

const props = withDefaults(defineProps<{ mode?: 'public' | 'admin' }>(), {
  mode: 'public',
});

const userStore = useUserStore();

async function handleLogout() {
  try {
    await apiClient.post('/v1/auth/logout');
  } catch {
    // 無論 API 是否成功，皆清除本地 session
  } finally {
    userStore.clearAuth();
    window.location.href = '/login.html';
  }
}
</script>
