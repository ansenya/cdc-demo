<script setup>
import { ref } from 'vue'

const options = [
  { label: 'Обычный', value: 'regular' },
  { label: 'Ngram', value: 'ngram' },
  { label: 'Fuzzy', value: 'fuzzy' },
  { label: 'Embedding', value: 'embedding' }
]

const query = ref('')
const showMenu = ref(false)
const selectedTypes = ref(options.map(opt => opt.value))

const emit = defineEmits(['search'])

const handleSearch = () => {
  emit('search', query.value.trim())

  emit('search', {
    query: query.value.trim(),
    searchTypes: selectedTypes.value
  })
}

const handleKeyPress = (event) => {
  if (event.key === 'Enter') {
    handleSearch()
  }
}
</script>

<template>
  <div class="flex w-full max-w-md mx-auto relative">
    <input
      v-model="query"
      @keypress="handleKeyPress"
      type="text"
      placeholder="Введите запрос"
      class="flex-1 border rounded-l-lg px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-300"
    >
    <button
      @click="handleSearch"
      class="bg-gray-400 text-white px-4 hover:bg-gray-600"
    >
      🔍
    </button>
    <button
      @click="showMenu = !showMenu"
      class="bg-gray-500 px-3 rounded-r-lg hover:bg-gray-600"
    >
      ⚙️
    </button>

    <div
      v-if="showMenu"
      class="absolute top-full right-0 mt-2 w-48 bg-white border rounded-lg shadow-lg z-10 p-2"
    >
      <div
        v-for="opt in options"
        :key="opt.value"
        class="flex items-center space-x-2 p-1"
      >
        <input
          type="checkbox"
          :id="opt.value"
          :value="opt.value"
          v-model="selectedTypes"
          class="cursor-pointer"
        />
        <label :for="opt.value" class="cursor-pointer text-sm text-black">{{ opt.label }}</label>
      </div>
    </div>
  </div>
</template>
