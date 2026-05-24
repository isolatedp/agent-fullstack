import { defineStore } from 'pinia';
import { ref } from 'vue';

export const useUserStore = defineStore('user', () => {
  const token = ref<string | null>(localStorage.getItem('auth_token'));
  const role = ref<string | null>(localStorage.getItem('user_role'));

  function setToken(newToken: string) {
    token.value = newToken;
    localStorage.setItem('auth_token', newToken);
  }

  function setRole(newRole: string) {
    role.value = newRole;
    localStorage.setItem('user_role', newRole);
  }

  function clearAuth() {
    token.value = null;
    role.value = null;
    localStorage.removeItem('auth_token');
    localStorage.removeItem('user_role');
  }

  return {
    token,
    role,
    setToken,
    setRole,
    clearAuth,
  };
});
