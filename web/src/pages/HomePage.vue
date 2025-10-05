<script setup>

import PostList from '../components/PostList.vue'
import { onMounted, ref, watch } from 'vue'
import { createPost, fetchPosts, searchPosts } from '../api/posts.js'
import { useSearchStore } from '../stores/searchStore.js'
import PostModal from '../components/PostModal.vue'

const searchStore = useSearchStore()

const posts = ref([])
const page = ref(1)
const limit = 10
const hasMore = ref(true)
const loading = ref(false)

const showModal = ref(false)

async function loadPosts(reset = false) {
  if (loading.value) return

  if (reset) {
    page.value = 1
    posts.value = []
    hasMore.value = true
  }

  if (!hasMore.value) return
  loading.value = true

  let result
  if (searchStore.searchQuery && searchStore.searchQuery.trim()) {
    result = await searchPosts(searchStore.searchQuery, searchStore.searchTypes, page.value, limit)
  } else {
    result = await fetchPosts(page.value, limit)
  }

  posts.value.push(...result.posts)
  hasMore.value = result.hasMore
  page.value += 1
  loading.value = false
}

function onScroll() {
  const scrollBottom = window.innerHeight + window.scrollY >= document.body.offsetHeight - 100
  if (scrollBottom) {
    loadPosts()
  }
}

function createNewPost() {
  showModal.value = true
}

async function saveNewPost(newPost) {
  await createPost(newPost)
  await loadPosts(true)
  showModal.value = false
}

async function deletePost(id) {
  posts.value = posts.value.filter((post) => post.id !== id)
}

watch(() => searchStore.submittedIndex, async (index) => {
  await loadPosts(true)
})

onMounted(() => {
  loadPosts()
  window.addEventListener('scroll', onScroll)
})
</script>

<template>
  <div class="justify-self-end">
    <button
      @click="createNewPost"
      class="fixed bottom-3 right-3 bg-teal-700 text-white px-4 py-2 rounded shadow-lg hover:bg-teal-800 cursor-pointer text-base whitespace-nowrap"
    >
      Создать новый пост
    </button>
  </div>
  <div class="flex flex-col">
    <PostList @deleted="deletePost" :posts="posts" class="mt-2" />
    <div v-if="loading" class="text-center p-4">Загрузка...</div>
    <div v-else-if="!hasMore" class="text-center p-4">Больше нет постов</div>
  </div>
  <PostModal
    v-if="showModal"
    type="create"
    @cancel="showModal = false"
    @save="saveNewPost"
  />
</template>
