import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useUserStore = defineStore('user', () => {
    const token = ref(localStorage.getItem('token') || '')
    const user = ref<any>(JSON.parse(localStorage.getItem('user') || '{}'))

    const roles = computed(() => {
        if (!user.value?.roles) return []
        return user.value.roles.map((r: any) => typeof r === 'string' ? r : r.name || r.slug)
    })

    const isAdmin = computed(() => {
        const roleNames = roles.value
        return roleNames.includes('admin') || roleNames.includes('Admin')
    })

    function hasRole(roleName: string): boolean {
        return roles.value.includes(roleName)
    }

    function login(userData: any, authToken: string) {
        token.value = authToken
        user.value = userData
        localStorage.setItem('token', authToken)
        localStorage.setItem('user', JSON.stringify(userData))
    }

    function logout() {
        token.value = ''
        user.value = {}
        localStorage.removeItem('token')
        localStorage.removeItem('user')
        window.location.href = '/login'
    }

    return { token, user, roles, isAdmin, hasRole, login, logout }
})
