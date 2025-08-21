import { createRouter, createWebHistory } from 'vue-router'
import Homepage from '@/components/Homepage.vue'
import Aboutproject from '@/components/Aboutproject.vue'

const routes = [
  { path: '/', name: 'Homepage', component: Homepage },
  { path: '/aboutproject', name: 'Aboutproject', component: Aboutproject }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
