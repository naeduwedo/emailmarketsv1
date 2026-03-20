import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

export interface User {
    id: string
    firstName: string
    lastName: string
    displayName: string
    email: string
    avatar?: string
    bio?: string
    website?: string
    joinDate: Date
}

export const useUserStore = defineStore('user', () => {
    const currentUser = ref<User | null>(null)
    const isLoading = ref(false)
    const isAuthenticated = computed(() => !!currentUser.value)

    const setAuthToken = (token: string) => {
        localStorage.setItem('auth_token', token)
        axios.defaults.headers.common['Authorization'] = `Bearer ${token}`
    }

    const getAuthToken = () => {
        return localStorage.getItem('auth_token')
    }

    const clearAuthToken = () => {
        localStorage.removeItem('auth_token')
        delete axios.defaults.headers.common['Authorization']
    }

    const login = async (email: string, password: string) => {
        if (!email || !password) {
            throw new Error('Email and password are required');
        }

        isLoading.value = true
        try {
            const response = await axios.post(`${API_BASE_URL}/api/login`, {
                username_or_email: email,
                password: password
            })

            if (response.data.token) {
                setAuthToken(response.data.token)
            }

            if (response.data.user) {
                currentUser.value = {
                    id: response.data.user.id?.toString() || '',
                    firstName: response.data.user.first_name || '',
                    lastName: response.data.user.last_name || '',
                    displayName: `${response.data.user.first_name || ''} ${response.data.user.last_name || ''}`.trim() || response.data.user.username || '',
                    email: response.data.user.email || email,
                    avatar: response.data.user.avatar || `https://api.dicebear.com/7.x/avataaars/svg?seed=${response.data.user.username || email}`,
                    bio: '',
                    website: '',
                    joinDate: new Date(response.data.user.created_at || Date.now())
                }
            }

            return { success: true }
        } catch (error: any) {
            console.error('Login error:', error)
            return {
                success: false,
                error: error.response?.data?.error || '登录失败，请检查您的凭据'
            }
        } finally {
            isLoading.value = false
        }
    }

    const register = async (userData: {
        firstName: string
        lastName: string
        email: string
        username: string
        password: string
    }) => {
        isLoading.value = true
        try {
            const response = await axios.post(`${API_BASE_URL}/api/register`, {
                username: userData.username,
                email: userData.email,
                password: userData.password,
                first_name: userData.firstName,
                last_name: userData.lastName
            })

            if (response.data.token) {
                setAuthToken(response.data.token)
            }

            if (response.data.user) {
                currentUser.value = {
                    id: response.data.user.id?.toString() || '',
                    firstName: response.data.user.first_name || '',
                    lastName: response.data.user.last_name || '',
                    displayName: `${response.data.user.first_name || ''} ${response.data.user.last_name || ''}`.trim() || response.data.user.username || '',
                    email: response.data.user.email || userData.email,
                    avatar: response.data.user.avatar || `https://api.dicebear.com/7.x/avataaars/svg?seed=${userData.username || userData.email}`,
                    bio: '',
                    website: '',
                    joinDate: new Date(response.data.user.created_at || Date.now())
                }
            }

            return { success: true }
        } catch (error: any) {
            console.error('Registration error:', error)
            return {
                success: false,
                error: error.response?.data?.error || '注册失败，请重试'
            }
        } finally {
            isLoading.value = false
        }
    }

    const logout = () => {
        currentUser.value = null
        clearAuthToken()
    }

    const fetchCurrentUser = async () => {
        const token = getAuthToken()
        if (!token) return null

        isLoading.value = true
        try {
            axios.defaults.headers.common['Authorization'] = `Bearer ${token}`
            const response = await axios.get(`${API_BASE_URL}/api/user/profile`)

            if (response.data.user) {
                currentUser.value = {
                    id: response.data.user.id?.toString() || '',
                    firstName: response.data.user.first_name || '',
                    lastName: response.data.user.last_name || '',
                    displayName: `${response.data.user.first_name || ''} ${response.data.user.last_name || ''}`.trim() || response.data.user.username || '',
                    email: response.data.user.email || '',
                    avatar: response.data.user.avatar || `https://api.dicebear.com/7.x/avataaars/svg?seed=${response.data.user.username || response.data.user.email}`,
                    bio: '',
                    website: '',
                    joinDate: new Date(response.data.user.created_at || Date.now())
                }
                return currentUser.value
            }
        } catch (error) {
            console.error('Fetch current user error:', error)
            logout()
        } finally {
            isLoading.value = false
        }
        return null
    }

    const updateUser = async (userData: Partial<User>) => {
        if (!currentUser.value) return { success: false, error: 'User not authenticated' }

        isLoading.value = true
        try {
            const token = getAuthToken()
            if (!token) {
                return { success: false, error: 'Not authenticated' }
            }

            const response = await axios.put(
                `${API_BASE_URL}/api/user/profile`,
                {
                    first_name: userData.firstName,
                    last_name: userData.lastName,
                    avatar: userData.avatar
                },
                {
                    headers: { Authorization: `Bearer ${token}` }
                }
            )

            if (response.data.user) {
                currentUser.value = {
                    ...currentUser.value,
                    firstName: response.data.user.first_name || currentUser.value.firstName,
                    lastName: response.data.user.last_name || currentUser.value.lastName,
                    displayName: `${response.data.user.first_name || ''} ${response.data.user.last_name || ''}`.trim() || currentUser.value.displayName,
                    avatar: response.data.user.avatar || currentUser.value.avatar
                }
            }

            return { success: true }
        } catch (error: any) {
            console.error('Update user error:', error)
            return {
                success: false,
                error: error.response?.data?.error || '更新失败，请重试'
            }
        } finally {
            isLoading.value = false
        }
    }

    return {
        currentUser,
        isLoading,
        isAuthenticated,
        login,
        register,
        logout,
        updateUser,
        fetchCurrentUser,
        getAuthToken
    }
})
