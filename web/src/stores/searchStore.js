import { defineStore } from 'pinia'

export const useSearchStore = defineStore('search', {
  state: () => ({
    searchQuery: '',
    searchTypes: [],
    submittedIndex: 0
  }),
  actions: {
    setSearchQuery(query, searchTypes) {
      this.searchQuery = query
      this.searchTypes = searchTypes
    },
    setSubmittedIndex() {
      this.submittedIndex += 1
      this.submittedIndex %= 100
    }
  }
})