import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createPinia } from 'pinia'
import App from './App.vue'
import Home from './views/Home.vue'
import Features from './views/Features.vue'
import Docs from './views/Docs.vue'
import CustomerServiceDemo from './views/CustomerServiceDemo.vue'
import Login from './views/Login.vue'
import Register from './views/Register.vue'
import Profile from './views/Profile.vue'
import Blog from './views/Blog.vue'
import PostDetail from './views/PostDetail.vue'
import Category from './views/Category.vue'
import Tag from './views/Tag.vue'
import Search from './views/Search.vue'
import EmailMarketing from './views/EmailMarketing.vue'
import i18n from './locales'

const routes = [
  { path: '/', component: Home },
  { path: '/features', component: Features },
  { path: '/docs', component: Docs },
  { path: '/customer-service-demo', component: CustomerServiceDemo },
  { path: '/login', component: Login },
  { path: '/register', component: Register },
  { path: '/profile', component: Profile },
  { path: '/blog', component: Blog },
  { path: '/post/:slug', component: PostDetail },
  { path: '/category/:slug', component: Category },
  { path: '/tag/:slug', component: Tag },
  { path: '/search', component: Search },
  { path: '/email-marketing', component: EmailMarketing },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  }
})

const pinia = createPinia()

createApp(App)
  .use(router)
  .use(pinia)
  .use(i18n)
  .mount('#app')
