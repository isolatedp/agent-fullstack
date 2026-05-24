<template>
  <div class="d-flex flex-column min-vh-100">
    <Navbar mode="public" />
    <main class="flex-grow-1 container py-5 text-center">
      <h1>Welcome to Agent Fullstack</h1>
      <p>This is the home page of the boilerplate project.</p>
      <a href="/login.html" class="btn btn-primary">前往登入</a>
    </main>
    <Footer />
  </div>
</template>

<script setup lang="ts">
import Navbar from '@/components/Navbar.vue';
import Footer from '@/components/Footer.vue';
</script>
