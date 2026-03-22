import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import MainLayout from '../layout/MainLayout.vue'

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
                meta: { title: 'Dashboard', icon: 'Odometer' }
            },
            {
                path: 'users',
                name: 'Users',
                component: () => import('../views/Users.vue'),
                meta: { title: '用户管理', icon: 'User' }
            },
            {
                path: 'posts',
                name: 'Posts',
                component: () => import('../views/Posts.vue'),
                meta: { title: '文章管理', icon: 'Document' }
            },
            {
                path: 'categories',
                name: 'Categories',
                component: () => import('../views/Categories.vue'),
                meta: { title: '分类/标签', icon: 'Collection' }
            },
            {
                path: 'media',
                name: 'Media',
                component: () => import('../views/Media.vue'),
                meta: { title: '媒体库', icon: 'Picture' }
            },
            {
                path: 'menus',
                name: 'Menus',
                component: () => import('../views/Menus.vue'),
                meta: { title: '菜单管理', icon: 'Menu' }
            },
            {
                path: 'comments',
                name: 'Comments',
                component: () => import('../views/Comments.vue'),
                meta: { title: '评论管理', icon: 'ChatDotRound' }
            },
            {
                path: 'customerservice',
                name: 'CustomerService',
                component: () => import('../views/CustomerService.vue'),
                meta: { title: '客服管理', icon: 'Headset' }
            },
            {
                path: 'live-monitor',
                name: 'LiveMonitor',
                component: () => import('../views/LiveMonitor.vue'),
                meta: { title: '监控大屏', icon: 'DataLine' }
            },
            {
                path: 'knowledgebase',
                name: 'KnowledgeBase',
                component: () => import('../views/KnowledgeBase.vue'),
                meta: { title: '知识库', icon: 'Books' }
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
                meta: { title: '系统设置', icon: 'Setting' }
            },
            {
                path: 'web3',
                name: 'Web3',
                meta: { title: 'Web3', icon: 'Wallet' },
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
    const isAuthenticated = localStorage.getItem('token')
    if (to.path !== '/login' && !isAuthenticated) {
        next('/login')
    } else {
        next()
    }
})

export default router
