import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { ElMessage } from 'element-plus'
import MainLayout from '../layout/MainLayout.vue'
import { useUserStore } from '../stores/user'

const routes: Array<RouteRecordRaw> = [
    {
        path: '/login',
        name: 'Login',
        component: () => import('../views/Login.vue'),
        meta: { requiresAuth: false }
    },
    {
        path: '/',
        component: MainLayout,
        redirect: '/dashboard',
        children: [
            {
                path: 'dashboard',
                name: 'Dashboard',
                component: () => import('../views/Dashboard.vue'),
                meta: { title: 'Dashboard', icon: 'Odometer', roles: ['admin', 'editor'] }
            },
            {
                path: 'users',
                name: 'Users',
                component: () => import('../views/Users.vue'),
                meta: { title: '用户管理', icon: 'User', roles: ['admin'] }
            },
            {
                path: 'posts',
                name: 'Posts',
                component: () => import('../views/Posts.vue'),
                meta: { title: '文章管理', icon: 'Document', roles: ['admin', 'editor', 'author'] }
            },
            {
                path: 'categories',
                name: 'Categories',
                component: () => import('../views/Categories.vue'),
                meta: { title: '分类/标签', icon: 'Collection', roles: ['admin', 'editor'] }
            },
            {
                path: 'media',
                name: 'Media',
                component: () => import('../views/Media.vue'),
                meta: { title: '媒体库', icon: 'Picture', roles: ['admin', 'editor'] }
            },
            {
                path: 'menus',
                name: 'Menus',
                component: () => import('../views/Menus.vue'),
                meta: { title: '菜单管理', icon: 'Menu', roles: ['admin'] }
            },
            {
                path: 'comments',
                name: 'Comments',
                component: () => import('../views/Comments.vue'),
                meta: { title: '评论管理', icon: 'ChatDotRound', roles: ['admin', 'editor', 'moderator'] }
            },
            {
                path: 'customerservice',
                name: 'CustomerService',
                component: () => import('../views/CustomerService.vue'),
                meta: { title: '客服管理', icon: 'Headset', roles: ['admin', 'support'] }
            },
            {
                path: 'live-monitor',
                name: 'LiveMonitor',
                component: () => import('../views/LiveMonitor.vue'),
                meta: { title: '监控大屏', icon: 'DataLine', roles: ['admin'] }
            },
            {
                path: 'knowledgebase',
                name: 'KnowledgeBase',
                component: () => import('../views/KnowledgeBase.vue'),
                meta: { title: '知识库', icon: 'Books', roles: ['admin', 'editor', 'author'] }
            },
            {
                path: 'profile',
                name: 'Profile',
                component: () => import('../views/Profile.vue'),
                meta: { title: '个人资料', icon: 'User' }
            },
            {
                path: 'settings',
                name: 'Settings',
                component: () => import('../views/AdminSettings.vue'),
                meta: { title: '系统设置', icon: 'Setting', roles: ['admin'] }
            },
            {
                path: 'web3',
                name: 'Web3',
                meta: { title: 'Web3', icon: 'Wallet', roles: ['admin'] },
                children: [
                    {
                        path: 'wallet',
                        name: 'Web3Wallet',
                        component: () => import('../views/web3/Wallet.vue'),
                        meta: { title: 'Wallet' }
                    },
                    {
                        path: 'transactions',
                        name: 'Web3Transactions',
                        component: () => import('../views/web3/Transactions.vue'),
                        meta: { title: 'Transactions' }
                    }
                ]
            }
        ]
    }
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

router.beforeEach((to, _from, next) => {
    const userStore = useUserStore()
    const isAuthenticated = !!localStorage.getItem('token')
    
    if (to.path !== '/login' && !isAuthenticated) {
        next('/login')
        return
    }
    
    if (to.path === '/login' && isAuthenticated) {
        next('/dashboard')
        return
    }
    
    if (to.meta.roles) {
        const requiredRoles = to.meta.roles as string[]
        if (!userStore.isAdmin && !requiredRoles.some(role => userStore.hasRole(role))) {
            ElMessage.error('您没有权限访问该页面')
            next('/dashboard')
            return
        }
    }
    
    next()
})

export default router
