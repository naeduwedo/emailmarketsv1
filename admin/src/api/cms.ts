import axios from 'axios'
import { ElMessage } from 'element-plus'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token && token !== 'mock-token' && token.split('.').length === 3) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

let isRefreshing = false
let refreshSubscribers: ((token: string) => void)[] = []

function subscribeTokenRefresh(cb: (token: string) => void) {
  refreshSubscribers.push(cb)
}

function onTokenRefreshed(token: string) {
  refreshSubscribers.forEach(cb => cb(token))
  refreshSubscribers = []
}

api.interceptors.response.use(
  (response) => response.data,
  async (error) => {
    const originalRequest = error.config

    if (error.response?.status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        return new Promise((resolve) => {
          subscribeTokenRefresh((token: string) => {
            originalRequest.headers.Authorization = `Bearer ${token}`
            resolve(api(originalRequest))
          })
        })
      }

      originalRequest._retry = true
      isRefreshing = true

      const refreshToken = localStorage.getItem('refresh_token')
      if (!refreshToken) {
        localStorage.removeItem('token')
        window.location.href = '/login'
        return Promise.reject(error)
      }

      try {
        const response = await axios.post(`${API_BASE_URL}/api/user/refresh-token`, {
          refresh_token: refreshToken
        })

        const { token: newToken, refresh_token: newRefreshToken } = response.data
        localStorage.setItem('token', newToken)
        localStorage.setItem('refresh_token', newRefreshToken)

        onTokenRefreshed(newToken)
        isRefreshing = false

        originalRequest.headers.Authorization = `Bearer ${newToken}`
        return api(originalRequest)
      } catch (refreshError) {
        isRefreshing = false
        localStorage.removeItem('token')
        localStorage.removeItem('refresh_token')
        window.location.href = '/login'
        return Promise.reject(refreshError)
      }
    }

    if (error.response) {
      const { status, data } = error.response
      if (status === 401) {
        localStorage.removeItem('token')
        window.location.href = '/login'
      } else if (status === 422) {
        ElMessage.error(data.message || 'Validation error')
      } else if (status >= 500) {
        ElMessage.error('Server error, please try again later')
      }
    }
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
  meta_title?: string
  meta_description?: string
  meta_keywords?: string
}

export interface Category {
  id: number
  name: string
  slug: string
  description: string
  parent_id: number | null
  sort: number
  image: string
  created_at: string
  updated_at: string
  children?: Category[]
  posts_count?: number
}

export interface Tag {
  id: number
  name: string
  slug: string
  count: number
  created_at: string
}

export interface Media {
  id: number
  file_name: string
  original_name: string
  file_path: string
  file_url: string
  file_size: number
  file_type: string
  mime_type: string
  extension: string
  width?: number
  height?: number
  thumbnails?: string
  title?: string
  alt?: string
  description?: string
  created_at: string
}

export interface Menu {
  id: number
  name: string
  title: string
  url: string
  icon: string
  target: string
  position: string
  parent_id: number
  sort: number
  is_active: boolean
  css_class: string
  description: string
  children?: Menu[]
}

export interface Comment {
  id: number
  post_id: number
  user_id: number
  parent_id: number
  content: string
  author_name: string
  author_email: string
  author_url: string
  status: 'pending' | 'approved' | 'spam' | 'trash'
  rating: number
  is_anonymous: boolean
  created_at: string
  post?: Post
  user?: User
  children?: Comment[]
}

export interface User {
  id: number
  username: string
  email: string
  first_name: string
  last_name: string
  avatar: string
  status: string
  created_at: string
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
  message?: string
}

export interface ApiResponse<T> {
  success: boolean
  data: T
  message?: string
}

const postService = {
  list: (params?: { page?: number; per_page?: number; status?: string; category_id?: number }) => {
    return api.get<PaginatedResponse<Post>>('/api/posts', { params })
  },
  get: (id: number) => {
    return api.get<ApiResponse<Post>>(`/api/posts/${id}`)
  },
  create: (data: Partial<Post>) => {
    return api.post<ApiResponse<Post>>('/api/cms/posts', data)
  },
  update: (id: number, data: Partial<Post>) => {
    return api.put<ApiResponse<Post>>(`/api/cms/posts/${id}`, data)
  },
  delete: (id: number) => {
    return api.delete(`/api/cms/posts/${id}`)
  },
  publish: (id: number) => {
    return api.post(`/api/cms/posts/${id}/publish`)
  }
}

const categoryService = {
  list: (params?: { tree?: boolean }) => {
    return api.get<Category[]>('/api/categories', { params })
  },
  get: (id: number) => {
    return api.get<ApiResponse<Category>>(`/api/categories/${id}`)
  },
  create: (data: Partial<Category>) => {
    return api.post<ApiResponse<Category>>('/api/cms/categories', data)
  },
  update: (id: number, data: Partial<Category>) => {
    return api.put<ApiResponse<Category>>(`/api/cms/categories/${id}`, data)
  },
  delete: (id: number) => {
    return api.delete(`/api/cms/categories/${id}`)
  }
}

const tagService = {
  list: (params?: { page?: number; per_page?: number }) => {
    return api.get<PaginatedResponse<Tag>>('/api/tags', { params })
  },
  create: (data: { name: string }) => {
    return api.post<ApiResponse<Tag>>('/api/cms/tags', data)
  },
  update: (id: number, data: { name: string }) => {
    return api.put<ApiResponse<Tag>>(`/api/cms/tags/${id}`, data)
  },
  delete: (id: number) => {
    return api.delete(`/api/cms/tags/${id}`)
  }
}

const mediaService = {
  list: (params?: { page?: number; per_page?: number; file_type?: string }) => {
    return api.get<PaginatedResponse<Media>>('/api/media', { params })
  },
  get: (id: number) => {
    return api.get<ApiResponse<Media>>(`/api/media/${id}`)
  },
  upload: (formData: FormData) => {
    return api.post<ApiResponse<Media[]>>('/api/cms/media/upload', formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })
  },
  update: (id: number, data: Partial<Media>) => {
    return api.put<ApiResponse<Media>>(`/api/cms/media/${id}`, data)
  },
  delete: (id: number) => {
    return api.delete(`/api/cms/media/${id}`)
  }
}

const menuService = {
  list: (params?: { position?: string }) => {
    return api.get<Menu[]>('/api/menus', { params })
  },
  get: (id: number) => {
    return api.get<ApiResponse<Menu>>(`/api/menus/${id}`)
  },
  create: (data: Partial<Menu>) => {
    return api.post<ApiResponse<Menu>>('/api/cms/menus', data)
  },
  update: (id: number, data: Partial<Menu>) => {
    return api.put<ApiResponse<Menu>>(`/api/cms/menus/${id}`, data)
  },
  delete: (id: number) => {
    return api.delete(`/api/cms/menus/${id}`)
  },
  reorder: (menuIds: number[]) => {
    return api.post('/api/cms/menus/reorder', { menu_ids: menuIds })
  }
}

const commentService = {
  list: (params?: { page?: number; per_page?: number; status?: string; post_id?: number }) => {
    return api.get<PaginatedResponse<Comment>>('/api/comments', { params })
  },
  get: (id: number) => {
    return api.get<ApiResponse<Comment>>(`/api/comments/${id}`)
  },
  create: (data: Partial<Comment>) => {
    return api.post<ApiResponse<Comment>>('/api/comments', data)
  },
  update: (id: number, data: Partial<Comment>) => {
    return api.put<ApiResponse<Comment>>(`/api/cms/comments/${id}`, data)
  },
  delete: (id: number) => {
    return api.delete(`/api/cms/comments/${id}`)
  },
  approve: (id: number) => {
    return api.post(`/api/cms/comments/${id}/approve`)
  },
  markAsSpam: (id: number) => {
    return api.post(`/api/cms/comments/${id}/spam`)
  }
}

// AI/Model Configuration Service
export interface AIModel {
  name: string
  model: string
  provider: string
}

export interface AIConfig {
  default_provider: string
  providers: {
    ollama?: {
      api_key: string
      api_base: string
      model: string
      temperature: number
      max_tokens: number
    }
  }
}

export interface OllamaModel {
  name: string
  model: string
}

const aiService = {
  // Get AI configuration
  getConfig: () => {
    return api.get<ApiResponse<AIConfig>>('/api/admin/ai/config')
  },
  
  // Save AI configuration
  saveConfig: (config: AIConfig) => {
    return api.post<ApiResponse<any>>('/api/admin/ai/config', config)
  },
  
  // Get available models from local Ollama (uses window.location to bypass CORS)
  getOllamaModels: (baseUrl: string = 'http://localhost:11434') => {
    return axios.get(`${baseUrl}/api/tags`)
  },
  
  // Test Ollama connection
  testOllama: (baseUrl: string) => {
    return axios.get(`${baseUrl}/api/tags`)
  }
}

export {
  api,
  postService,
  categoryService,
  tagService,
  mediaService,
  menuService,
  commentService,
  aiService
}
export type { AIModel, AIConfig, OllamaModel }

export default api
