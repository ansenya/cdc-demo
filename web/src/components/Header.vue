<script setup>
import SearchBar from './SearchBar.vue'
import { useSearchStore } from '../stores/searchStore.js'
import { ref, onMounted } from 'vue'
import { getMagicNumbers, updateMagicNumbers } from '../api/posts.js'

const searchStore = useSearchStore()
const showMenu = ref(false)

const weights = ref([])

const loadWeights = async () => {
  try {
    const res = await getMagicNumbers()
    weights.value = res
    console.log(res)
  } catch (e) {
    console.error('failed to load magic numbers', e)
  }
}

const updateWeight = async (key, value) => {
  try {
    await updateMagicNumbers([{ key, value: parseFloat(value) }])
  } catch (e) {
    console.error(`failed to update ${key}`, e)
  }
}

onMounted(loadWeights)

const handleSearch = ({ query, searchTypes }) => {
  searchStore.setSearchQuery(query, searchTypes)
  searchStore.setSubmittedIndex()
}
</script>

<template>
  <header class="bg-gray-800 text-white p-4">
    <div class="grid grid-cols-3 items-center gap-4">
      <div class="justify-self-start">
        <RouterLink to="/">
          <h1 class="text-xl font-bold whitespace-nowrap">CDC Демо</h1>
        </RouterLink>
      </div>

      <div class="justify-self-stretch">
        <SearchBar @search="handleSearch"></SearchBar>
      </div>

      <div class="justify-self-end relative">
        <button
          @click="showMenu = !showMenu"
          class="bg-gray-500 px-3 rounded hover:bg-gray-600"
        >
          Веса ⚙️
        </button>

        <div
          v-if="showMenu"
          class="absolute top-full right-0 mt-2 w-64 bg-white border rounded-lg shadow-lg z-10 p-2 text-black"
        >
          <div
            v-for="opt in weights"
            :key="opt.key"
            class="flex items-center justify-between space-x-2 p-1"
          >
            <label :for="opt.key" class="text-sm font-medium">{{ opt.key }}</label>
            <input
              type="number"
              step="0.05"
              class="border rounded p-1 w-20 text-right"
              v-model.number="opt.value"
              @change="updateWeight(opt.key, opt.value)"
            />
          </div>
        </div>
      </div>
    </div>
  </header>
</template>
