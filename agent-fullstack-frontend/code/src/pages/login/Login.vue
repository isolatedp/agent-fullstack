<template>
  <div class="d-flex flex-column min-vh-100">
    <Navbar mode="public" />
    <main class="flex-grow-1 d-flex align-items-center">
      <div class="container">
        <div class="row justify-content-center">
          <div class="col-md-4">
            <div class="card">
              <div class="card-body">
                <h3 class="card-title text-center mb-4">Login</h3>
                <form @submit.prevent="handleLogin">
                  <div class="mb-3">
                    <label for="username" class="form-label">Username</label>
                    <input type="text" id="username" v-model="form.username" class="form-control" required :disabled="loading">
                  </div>
                  <div class="mb-3">
                    <label for="password" class="form-label">Password</label>
                    <input type="password" id="password" v-model="form.password" class="form-control" required :disabled="loading">
                  </div>
                  <div v-if="errorMessage" class="alert alert-danger py-2 mb-3">
                    {{ errorMessage }}
                  </div>
                  <button type="submit" class="btn btn-primary w-100" :disabled="loading">
                    <span v-if="loading">Logging in...</span>
                    <span v-else>Login</span>
                  </button>
                </form>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>
    <Footer />
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import Navbar from '@/components/Navbar.vue';
import Footer from '@/components/Footer.vue';
import apiClient from '@/api/index';
import { useUserStore } from '@/store/user';

const userStore = useUserStore();

const form = reactive({
  username: '',
  password: ''
});

const loading = ref(false);
const errorMessage = ref('');

const handleLogin = async () => {
  loading.value = true;
  errorMessage.value = '';

  try {
    const result = await apiClient.post<any, any>('/v1/auth/login', {
      username: form.username,
      password: form.password,
    });
    userStore.setToken(result.data);
    window.location.href = '/admin.html';
  } catch (err: any) {
    errorMessage.value = err.message || '登入失敗，請確認帳號與密碼。';
  } finally {
    loading.value = false;
  }
};
</script>
