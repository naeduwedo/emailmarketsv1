import { ref, computed } from 'vue'
import { defineStore } from 'pinia'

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
    // State
    const currentUser = ref<User | null>(null)
    const isLoading = ref(false)
    const isAuthenticated = computed(() => !!currentUser.value)

    // Actions
    const login = async (email: string, password: string) => {
        // In a real app, we would send email and password to the backend
        // For this mock implementation, we'll just verify that both parameters exist
        if (!email || !password) {
            throw new Error('Email and password are required');
        }

        isLoading.value = true
        try {
            // Simulate API call - in a real app, we would send email and password to the backend
            await new Promise(resolve => setTimeout(resolve, 1000))

            // Mock user data - in a real app, this would come from the API
            currentUser.value = {
                id: '1',
                firstName: 'Clark',
                lastName: 'Zhu',
                displayName: 'Clark Zhu',
                email,
                avatar: '',
                bio: '热爱编程和开源技术，专注于构建高质量的应用程序。',
                website: 'https://example.com',
                joinDate: new Date('2023-01-15')
            }

            return { success: true }
        } catch (error) {
            console.error('Login error:', error)
            return {
                success: false,
                error: '登录失败，请检查您的凭据'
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
            // Simulate API call - in a real app, we would send the password to the backend
            await new Promise(resolve => setTimeout(resolve, 1000))

            // Mock user data - in a real app, this would come from the API
            currentUser.value = {
                id: '1',
                firstName: userData.firstName,
                lastName: userData.lastName,
                displayName: `${userData.firstName} ${userData.lastName}`,
                email: userData.email,
                avatar: '',
                bio: '',
                website: '',
                joinDate: new Date()
            }

            return { success: true }
        } catch (error) {
            console.error('Registration error:', error)
            return {
                success: false,
                error: '注册失败，请重试'
            }
        } finally {
            isLoading.value = false
        }
    }

    const logout = () => {
        currentUser.value = null
    }

    const updateUser = async (userData: Partial<User>) => {
        if (!currentUser.value) return { success: false, error: 'User not authenticated' }

        isLoading.value = true
        try {
            // Simulate API call
            await new Promise(resolve => setTimeout(resolve, 500))

            Object.assign(currentUser.value, userData)

            return { success: true }
        } catch (error) {
            console.error('Update user error:', error)
            return {
                success: false,
                error: '更新失败，请重试'
            }
        } finally {
            isLoading.value = false
        }
    }

    return {
        // State
        currentUser,
        isLoading,
        isAuthenticated,

        // Actions
        login,
        register,
        logout,
        updateUser
    }
})