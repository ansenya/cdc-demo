<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  type: { type: String, required: true }, // 'edit' | 'create'
  post: { type: Object, required: false } // при create можно не передавать
})

const emit = defineEmits(['cancel', 'save'])

const localPost = ref({ title: '', body: '' })

// следим за props.post и копируем внутрь
watch(
  () => props.post,
  (newPost) => {
    if (newPost) {
      localPost.value = { ...newPost }
    } else {
      localPost.value = { title: '', body: '' }
    }
  },
  { immediate: true }
)

function cancel() {
  emit('cancel')
}

function save() {
  emit('save', localPost.value)
}
</script>

<template>
  <div class="fixed inset-0 bg-black/40 bg-opacity-50 flex justify-center items-center mb-0">
    <div class="flex flex-col bg-white rounded-lg p-6 min-w-2xl h-140 shadow-lg relative">
      <h3 class="text-lg font-bold mb-4">
        {{ props.type === 'edit' ? 'Редактировать пост' : 'Создать пост' }}
      </h3>
      <input v-model="localPost.title" placeholder="Заголовок" class="w-full border px-2 py-1 mb-2 rounded" />
      <textarea v-model="localPost.body" placeholder="Текст" class="w-full h-full border px-2 py-1 rounded mb-4"></textarea>
      <div class="flex justify-end gap-2">
        <button @click="cancel" class="px-3 py-1 bg-gray-300 rounded hover:bg-gray-400">Отмена</button>
        <button @click="save" class="px-3 py-1 bg-green-500 text-white rounded hover:bg-green-600">Сохранить</button>
      </div>
    </div>
  </div>
</template>
