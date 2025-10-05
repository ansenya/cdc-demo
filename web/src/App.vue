<script setup>
import Header from './components/Header.vue'

</script>

<template>
  <div class="flex flex-col min-h-screen">
    <Header></Header>

    <main class="flex-1 p-6">
      <RouterView></RouterView>
    </main>

    <footer class="bg-gray-100 text-gray-600 text-center p-4">
      © 2025 CDC Демо
    </footer>
  </div>
</template>

