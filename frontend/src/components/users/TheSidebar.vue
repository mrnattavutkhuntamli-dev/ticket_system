<script setup>
import { onMounted, ref } from 'vue';
import { useProfile } from '@/composables/profile/useProfile';

// ดึงฟังก์ชันและข้อมูลจาก Composable
const { useData, fetchProfile, logout } = useProfile();

const props = defineProps({
  isCollapsed: Boolean,
  isMobileOpen: Boolean,
})

const showProfileMenu = ref(false)

const toggleProfileMenu = () => {
  showProfileMenu.value = !showProfileMenu.value
}

onMounted(() => {
  fetchProfile() // เรียกใช้แทน getSession เดิม
})
</script>

<template>
  <aside 
    id="sidebar" 
    :class="[
      'bg-gradient-to-b from-slate-900 via-slate-900 to-slate-950 text-slate-300 flex flex-col shadow-2xl h-screen transition-all duration-300 ease-in-out shrink-0 z-30 border-r border-slate-800/50',
      { 'w-72 md:flex hidden': !props.isCollapsed, 'w-20 md:flex hidden': props.isCollapsed }, 
      { 'fixed inset-y-0 left-0 z-40 flex w-72': props.isMobileOpen } 
    ]"
  >
    <!-- Header/Logo Section -->
    <div :class="[
      'p-5 flex items-center border-b border-slate-800/50 bg-gradient-to-r from-blue-600/10 to-purple-600/10 backdrop-blur-sm',
      props.isCollapsed ? 'justify-center' : 'justify-start'
    ]">
      <div v-if="!props.isCollapsed" class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center shadow-lg shadow-blue-500/20">
          <i class="fa-solid fa-headset text-xl text-white"></i>
        </div>
        <div>
          <h1 class="text-xl font-bold bg-gradient-to-r from-blue-400 to-purple-400 bg-clip-text text-transparent">
            HelpDesk
          </h1>
          <p class="text-xs text-slate-500">Support System</p>
        </div>
      </div>
      <div v-else class="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center shadow-lg shadow-blue-500/20">
        <i class="fa-solid fa-headset text-xl text-white"></i>
      </div>
    </div>

    <!-- Navigation Menu -->
    <nav class="flex-1 px-3 py-4 space-y-2 overflow-y-auto overflow-x-hidden custom-scrollbar">
      <!-- Main Section -->
      <div class="space-y-1">
        <p v-if="!props.isCollapsed" class="px-3 py-2 text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-2">
          <span class="w-1 h-4 bg-blue-500 rounded-full"></span>
          Main Menu
        </p>
        
        <RouterLink 
          to="/user/dashboard" 
          class="group flex items-center gap-3 px-3 py-3 rounded-xl text-sm font-medium hover:bg-slate-800/50 transition-all duration-200" 
          :class="{ 'justify-center': props.isCollapsed }"
          active-class="bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30 scale-[1.02]"
        >
          <div class="w-10 h-10 rounded-lg bg-slate-800/50 group-hover:bg-slate-700/50 flex items-center justify-center transition-colors">
            <i class="fa-solid fa-chart-line text-lg group-hover:scale-110 transition-transform"></i>
          </div>
          <span v-if="!props.isCollapsed" class="flex-1">Dashboard</span>
          <i v-if="!props.isCollapsed" class="fa-solid fa-chevron-right text-xs opacity-0 group-hover:opacity-100 transition-opacity"></i>
        </RouterLink>
        
        <RouterLink 
          to="/user/tickets" 
          class="group flex items-center gap-3 px-3 py-3 rounded-xl text-sm font-medium hover:bg-slate-800/50 transition-all duration-200 relative" 
          :class="{ 'justify-center': props.isCollapsed }"
          active-class="bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30 scale-[1.02]"
        >
          <div class="w-10 h-10 rounded-lg bg-slate-800/50 group-hover:bg-slate-700/50 flex items-center justify-center transition-colors relative">
            <i class="fa-solid fa-ticket text-lg group-hover:scale-110 transition-transform"></i>
          </div>
          <span v-if="!props.isCollapsed" class="flex-1">All Tickets</span>
        </RouterLink>
      </div>
    </nav>

    <!-- Profile Section -->
    <div class="border-t border-slate-800/50 shrink-0 relative bg-slate-900/50 backdrop-blur-sm">
      <!-- Collapsed State -->
      <div v-if="props.isCollapsed" class="p-4 flex justify-center">
        <button 
          @click="toggleProfileMenu" 
          class="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-white font-bold hover:shadow-lg hover:shadow-blue-500/30 transition-all duration-200 hover:scale-105 ring-2 ring-slate-800 hover:ring-blue-500"
        >
          {{ useData.name.charAt(0).toUpperCase() }}
        </button>
      </div>

      <!-- Expanded State -->
      <div v-else class="p-4">
        <button 
          @click="toggleProfileMenu" 
          class="w-full flex items-center gap-3 hover:bg-slate-800/50 p-3 rounded-xl transition-all duration-200 group"
        >
          <div class="relative">
            <div class="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-white font-bold shrink-0 ring-2 ring-slate-800 group-hover:ring-blue-500 transition-all shadow-lg">
              {{ useData.name.charAt(0).toUpperCase() }}
            </div>
            <div class="absolute -bottom-1 -right-1 w-4 h-4 bg-green-500 rounded-full border-2 border-slate-900"></div>
          </div>
          <div class="text-sm flex-1 text-left">
            <p class="text-white font-semibold truncate">{{ useData.name }}</p>
            <p class="text-xs text-slate-400 flex items-center gap-1">
              <i class="fa-solid fa-shield-halved text-[10px]"></i>
             {{ useData.role }}
            </p>
          </div>
          <i 
            class="fa-solid fa-chevron-up text-xs text-slate-500 transition-transform duration-200" 
            :class="{ 'rotate-180': showProfileMenu }"
          ></i>
        </button>
      </div>

      <!-- Dropdown Menu -->
      <Transition
        enter-active-class="transition ease-out duration-200"
        enter-from-class="opacity-0 transform translate-y-2"
        enter-to-class="opacity-100 transform translate-y-0"
        leave-active-class="transition ease-in duration-150"
        leave-from-class="opacity-100 transform translate-y-0"
        leave-to-class="opacity-0 transform translate-y-2"
      >
        <div 
          v-if="showProfileMenu" 
          :class="[
            'absolute bottom-full mb-3 bg-slate-800 rounded-xl shadow-2xl border border-slate-700/50 overflow-hidden z-50 backdrop-blur-xl',
            props.isCollapsed ? 'left-full ml-3 w-56' : 'left-4 right-4'
          ]"
        >
          <div class="p-2 space-y-1">
            <RouterLink 
              to="/user/profile" 
              @click="showProfileMenu = false"
              class="flex items-center gap-3 px-4 py-3 hover:bg-slate-700/50 rounded-lg transition-all duration-200 text-sm group"
              active-class="bg-blue-600/20 text-blue-400"
            >
              <div class="w-8 h-8 rounded-lg bg-slate-700/50 flex items-center justify-center group-hover:bg-blue-600/20 transition-colors">
                <i class="fa-solid fa-user text-blue-400"></i>
              </div>
              <span class="text-white font-medium">Edit Profile</span>
            </RouterLink>
            
            <button 
              @click="logout"
              class="w-full flex items-center gap-3 px-4 py-3 hover:bg-red-500/10 rounded-lg transition-all duration-200 text-sm text-left group"
            >
              <div class="w-8 h-8 rounded-lg bg-slate-700/50 flex items-center justify-center group-hover:bg-red-500/20 transition-colors">
                <i class="fa-solid fa-arrow-right-from-bracket text-red-400"></i>
              </div>
              <span class="text-white font-medium">Logout</span>
            </button>
          </div>
        </div>
      </Transition>
    </div>
  </aside>
</template>

<style scoped>
/* Custom Scrollbar */
.custom-scrollbar::-webkit-scrollbar {
  width: 4px;
}

.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}

.custom-scrollbar::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.3);
  border-radius: 10px;
}

.custom-scrollbar::-webkit-scrollbar-thumb:hover {
  background: rgba(148, 163, 184, 0.5);
}
</style>