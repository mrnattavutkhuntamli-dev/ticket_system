<script setup>
import { ref, onMounted } from 'vue' // <<< นำเข้า onMounted
// import TheSidebar from '../components/admin/TheSidebar.vue'
// import TheHeader from '../components/admin/TheHeader.vue'
import TheHeader from '@/components/admin/TheHeader.vue'
import TheSidebar from '@/components/admin/TheSidebar.vue'
import { RouterView } from 'vue-router' 

const isCollapsed = ref(false)
const isMobileOpen = ref(false)

const toggleMobileSidebar = () => {
  isMobileOpen.value = !isMobileOpen.value
}

// ** Logic การสลับสถานะ Sidebar **
const toggleDesktopSidebar = () => {
  // ตรวจสอบว่า window มีอยู่จริงก่อนใช้งาน
  if (typeof window !== 'undefined' && window.innerWidth >= 768) {
    isCollapsed.value = !isCollapsed.value
  } else {
    toggleMobileSidebar()
  }
}

// ** ตั้งค่าเริ่มต้นเมื่อ Component ถูก Mount **
onMounted(() => {
    // ป้องกัน Sidebar Collapsed บน Mobile เมื่อโหลดครั้งแรก
    if (window.innerWidth < 768) {
        isCollapsed.value = true;
    }
});
</script>

<template>
  <div class="h-screen flex overflow-hidden">
    <TheSidebar :is-collapsed="isCollapsed" :is-mobile-open="isMobileOpen"/>
    
    <div v-show="isMobileOpen" @click="toggleMobileSidebar" class="fixed inset-0 bg-gray-900 bg-opacity-50 z-20 lg:hidden"></div>
    
    <div class="flex-1 flex flex-col overflow-hidden relative">
      <TheHeader @toggle-sidebar="toggleDesktopSidebar" />
      <main class="flex-1 overflow-auto p-4 sm:p-8 bg-gray-50">
        <RouterView /> 
      </main>
    </div>
  </div>
</template>