import { createApp } from 'vue';
import { createPinia } from 'pinia';
import Login from './Login.vue';
import '@/assets/scss/main.scss';

createApp(Login).use(createPinia()).mount('#app');
