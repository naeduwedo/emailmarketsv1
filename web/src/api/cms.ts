import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

api.interceptors.response.use(
  (response) => response.data,
  (error) => {
    console.error('API Error:', error)
    return Promise.reject(error)
  }
)

export interface Post {
  id: number
  title: string
  slug: string
  content: string
  excerpt: string
  featured_image: string
  status: 'draft' | 'published' | 'archived'
  author_id: number
  category_id: number
  view_count: number
  like_count: number
  comment_count: number
  published_at: string | null
  created_at: string
  updated_at: string
  author?: User
  category?: Category
  tags?: Tag[]
}

export interface Category {
  id: number
  name: string
  slug: string
  description: string
  parent_id: number | null
  sort: number
  posts_count?: number
  children?: Category[]
}

export interface Tag {
  id: number
  name: string
  slug: string
  count: number
}

export interface User {
  id: number
  username: string
  email: string
  first_name: string
  last_name: string
  avatar: string
}

export interface Comment {
  id: number
  post_id: number
  user_id: number
  parent_id: number
  content: string
  author_name: string
  author_email: string
  status: string
  created_at: string
  user?: User
  children?: Comment[]
}

export interface Menu {
  id: number
  name: string
  title: string
  url: string
  icon: string
  target: string
  position: string
  sort: number
  is_active: boolean
  children?: Menu[]
}

export interface PaginatedResponse<T> {
  success: boolean
  data: T[]
  meta: {
    current_page: number
    per_page: number
    total: number
    total_pages: number
  }
}

export interface ApiResponse<T> {
  success: boolean
  data: T
  message?: string
}

export interface MenuResponse {
  success: boolean
  data: Menu[]
}

const postService = {
  list: (params?: { page?: number; per_page?: number; status?: string; category_id?: number; author_id?: number }) => {
    return api.get<PaginatedResponse<Post>>('/api/posts', { params })
  },
  get: (idOrSlug: number | string) => {
    const identifier = typeof idOrSlug === 'number' ? idOrSlug : idOrSlug
    return api.get<ApiResponse<Post>>(`/api/posts/${identifier}`)
  },
  like: (id: number) => {
    return api.post(`/api/posts/${id}/like`)
  },
  view: (id: number) => {
    return api.post(`/api/posts/${id}/view`)
  }
}

const categoryService = {
  list: (params?: { tree?: boolean }) => {
    return api.get<Category[] | PaginatedResponse<Category>>('/api/categories', { params })
  },
  get: (slug: string) => {
    return api.get<ApiResponse<Category>>(`/api/categories/${slug}`)
  },
  getBySlug: (slug: string) => {
    return api.get<ApiResponse<Category>>(`/api/categories/${slug}`)
  }
}

const tagService = {
  list: (params?: { page?: number; per_page?: number }) => {
    return api.get<PaginatedResponse<Tag>>('/api/tags', { params })
  },
  get: (slug: string) => {
    return api.get<ApiResponse<Tag>>(`/api/tags/${slug}`)
  }
}

const commentService = {
  list: (params?: { post_id?: number; page?: number; per_page?: number; status?: string }) => {
    return api.get<PaginatedResponse<Comment>>('/api/comments', { params })
  },
  create: (data: { post_id: number; content: string; author_name?: string; author_email?: string; parent_id?: number }) => {
    return api.post<ApiResponse<Comment>>('/api/comments', data)
  }
}

const menuService = {
  list: (params?: { position?: string }) => {
    return api.get<Menu[]>('/api/menus', { params })
  }
}

const userService = {
  get: (id: number) => {
    return api.get<ApiResponse<User>>(`/api/user/${id}`)
  },
  getByUsername: (username: string) => {
    return api.get<ApiResponse<User>>(`/api/user/${username}`)
  }
}

const searchService = {
  search: (query: string, params?: { page?: number; per_page?: number }) => {
    return api.get<PaginatedResponse<Post>>('/api/search', { params: { q: query, ...params } })
  }
}

export {
  api,
  postService,
  categoryService,
  tagService,
  commentService,
  menuService,
  userService,
  searchService
}

export default api
