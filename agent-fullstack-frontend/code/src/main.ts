import { createApp } from 'vue';
import { createPinia } from 'pinia';
import Home from './pages/home/Home.vue';
import './assets/scss/main.scss';

createApp(Home).use(createPinia()).mount('#app');
