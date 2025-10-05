<script setup>
import PostItem from './PostItem.vue'

const props = defineProps({
  posts: {
    type: Array,
    required: true
  }
})

function handleDeleted(postId) {
  emit('deleted', postId)
}

const emit = defineEmits(['deleted'])
</script>

<template>
  <div class="space-y-4">
    <PostItem @deleted="handleDeleted" v-for="post in posts" :key="post.id" :post="post" />
  </div>
</template>
