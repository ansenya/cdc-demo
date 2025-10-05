const BASE_URL = 'http://localhost:8082'

export async function fetchPosts(page = 1, limit = 10) {
  const res = await fetch(`${BASE_URL}/posts?page=${page}&limit=${limit}`)
  return res.json()
}

export async function fetchPost(id) {
  const res = await fetch(`${BASE_URL}/posts/${id}`)
  return res.json()
}

export async function createPost(post) {
  const res = await fetch(`${BASE_URL}/posts`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(post)
  })
  return res.json()
}

export async function updatePost(id, post) {
  const res = await fetch(`${BASE_URL}/posts/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(post)
  })
  return res.json()
}

export async function deletePost(id) {
  await fetch(`${BASE_URL}/posts/${id}`, { method: 'DELETE' })
}

export async function searchPosts(query, searchTypes = [], page = 1, limit = 10) {
  const params = new URLSearchParams()
  params.append('q', query)
  params.append('page', page)
  params.append('limit', limit)

  searchTypes.forEach(type => params.append('searchTypes', type))

  const res = await fetch(`${BASE_URL}/posts/search?${params.toString()}`)
  return res.json()
}

export async function getMagicNumbers() {
  const res = await fetch(`${BASE_URL}/settings/magic-numbers`)
  return res.json()
}

export async function updateMagicNumbers(weights) {
  const res = await fetch(`${BASE_URL}/settings/magic-numbers`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(
      weights.map(w => ({
        key: w.key,
        value: parseFloat(w.value)
      }))
    )
  })

  return res.json()
}