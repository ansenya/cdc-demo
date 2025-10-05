<script setup>
import { computed, onMounted, ref } from 'vue'
import { deletePost, updatePost } from '../api/posts.js'
import PostModal from './PostModal.vue'

const props = defineProps({
  post: {
    type: Object,
    required: true
  }
})
const showModal = ref(false)
const expanded = ref(false)

function openModal() {
  showModal.value = true
}

async function updatePostHandler(editedPost) {
  await updatePost(editedPost.id, editedPost)
  Object.assign(props.post, editedPost)
  showModal.value = false
}

async function deleteHandler() {
  await deletePost(props.post.id)
  emit('deleted', props.post.id)
}

function toggleBody() {
  expanded.value = !expanded.value
}

const isUpdated = computed(() => {
  return props.post.updated_at !== props.post.created_at
})

const emit = defineEmits(['deleted'])
</script>

<template>
  <div class="border rounded-lg p-4 shadow hover:shadow-md transition">
    <div class="flex justify-between items-center">
      <h2 class="text-xl font-bold mb-2">{{ post.title }}</h2>
      <p>Score: {{ post.score || 1.0 }}</p>
    </div>
    <p
      :class="expanded ? '' : 'line-clamp-3'"
      class="text-gray-700 mb-1 whitespace-pre-line"
    >
      {{ post.body }}
    </p>

    <div class="flex justify-between items-center">
      <small
        class="text-gray-500 mb-3 cursor-pointer underline"
        @click="toggleBody"
      >
        {{ expanded ? 'Скрыть' : 'Читать далее' }}
      </small>
      <div class="text-sm text-gray-500">
        <span>Опубликовано: {{ new Date(post.created_at).toLocaleDateString() }}</span>
        <template v-if="isUpdated">
          <p></p>
          <span class="italic">Ред.:</span> {{ new Date(post.updated_at).toLocaleDateString() }}
        </template>
      </div>
    </div>
    <div class="flex gap-2">
      <button @click="openModal" class="px-3 py-1 bg-blue-500 text-white rounded hover:bg-blue-600 cursor-pointer">
        Редактировать
      </button>
      <button @click="deleteHandler" class="px-3 py-1 bg-red-500 text-white rounded hover:bg-red-600 cursor-pointer">
        Удалить
      </button>
    </div>
  </div>
  <PostModal
    v-if="showModal"
    type="edit"
    :post="post"
    @cancel="showModal = false"
    @save="updatePostHandler"
  />
</template>
