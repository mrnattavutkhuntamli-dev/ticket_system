<script setup>
import { onMounted, onUnmounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import { useAdminProfile } from '@/composables/profile/useAdminProfile';

const props = defineProps({
  isCollapsed: Boolean,
  isMobileOpen: Boolean,
})

const { useData, totalTickets, fetchProfile, fetchTotalTickets, handleLogout } = useAdminProfile();
const showProfileMenu = ref(false);
let timer = null;

const toggleProfileMenu = () => { showProfileMenu.value = !showProfileMenu.value; }
const handleVisibilityChange = () => { if (document.visibilityState === 'visible') fetchTotalTickets(); }

onMounted(() => {
  fetchProfile();
  fetchTotalTickets();
  document.addEventListener('visibilitychange', handleVisibilityChange);
  timer = setInterval(fetchTotalTickets, 30000);
});

onUnmounted(() => {
  if (timer) clearInterval(timer);
  document.removeEventListener('visibilitychange', handleVisibilityChange);
});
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
    <div :class="['p-5 flex items-center border-b border-slate-800/50 bg-gradient-to-r from-blue-600/10 to-purple-600/10 backdrop-blur-sm', props.isCollapsed ? 'justify-center' : 'justify-start']">
      <div v-if="!props.isCollapsed" class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center shadow-lg shadow-blue-500/20">
          <i class="fa-solid fa-headset text-xl text-white"></i>
        </div>
        <div>
          <h1 class="text-xl font-bold bg-gradient-to-r from-blue-400 to-purple-400 bg-clip-text text-transparent">HelpDesk</h1>
          <p class="text-xs text-slate-500">Admin Control</p>
        </div>
      </div>
      <div v-else class="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-500 to-blue-600 flex items-center justify-center shadow-lg shadow-blue-500/20">
        <i class="fa-solid fa-headset text-xl text-white"></i>
      </div>
    </div>

    <nav class="flex-1 px-3 py-4 space-y-2 overflow-y-auto overflow-x-hidden custom-scrollbar">
      
      <div class="space-y-1">
        <p v-if="!props.isCollapsed" class="px-3 py-2 text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-2">
          <span class="w-1 h-4 bg-blue-500 rounded-full"></span> Main Menu
        </p>
        
        <RouterLink to="/admin/dashboard" class="group flex items-center gap-3 px-3 py-3 rounded-xl text-sm font-medium hover:bg-slate-800/50 transition-all duration-200" :class="{ 'justify-center': props.isCollapsed }" active-class="bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30">
          <div class="w-10 h-10 rounded-lg bg-slate-800/50 group-hover:bg-slate-700/50 flex items-center justify-center transition-colors">
            <i class="fa-solid fa-chart-line text-lg group-hover:scale-110 transition-transform"></i>
          </div>
          <span v-if="!props.isCollapsed" class="flex-1">Dashboard</span>
        </RouterLink>

        <RouterLink to="/admin/tickets" class="group flex items-center gap-3 px-3 py-3 rounded-xl text-sm font-medium hover:bg-slate-800/50 transition-all duration-200 relative" :class="{ 'justify-center': props.isCollapsed }" active-class="bg-gradient-to-r from-blue-600 to-blue-500 text-white shadow-lg shadow-blue-500/30">
          <div class="w-10 h-10 rounded-lg bg-slate-800/50 group-hover:bg-slate-700/50 flex items-center justify-center transition-colors relative">
            <i class="fa-solid fa-ticket text-lg group-hover:scale-110 transition-transform"></i>
            <span v-if="totalTickets > 0 && props.isCollapsed" class="absolute -top-1 -right-1 w-5 h-5 bg-red-500 text-white text-[10px] rounded-full flex items-center justify-center font-bold animate-pulse ring-2 ring-slate-900">
              {{ totalTickets > 9 ? '9+' : totalTickets }}
            </span>
          </div>
          <span v-if="!props.isCollapsed" class="flex-1">All Tickets</span>
          <span v-if="!props.isCollapsed && totalTickets > 0" class="px-2.5 py-1 rounded-lg text-[10px] font-bold animate-pulse bg-red-500 text-white shadow-lg">
            {{ totalTickets }}
          </span>
        </RouterLink>
      </div>

      <div class="pt-4">
        <p v-if="!props.isCollapsed" class="px-3 py-2 text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-2">
          <span class="w-1 h-4 bg-purple-500 rounded-full"></span> Analytics
        </p>
        
        <details v-if="!props.isCollapsed" class="group/details px-1">
          <summary class="flex items-center justify-between px-3 py-3 text-sm font-medium rounded-xl cursor-pointer hover:bg-slate-800/50 transition-all duration-200 list-none group">
            <div class="flex items-center gap-3">
              <div class="w-10 h-10 rounded-lg bg-slate-800/50 group-hover:bg-slate-700/50 flex items-center justify-center">
                <i class="fa-solid fa-chart-pie text-lg text-purple-400 group-hover:scale-110 transition-transform"></i>
              </div>
              <span>Reports</span>
            </div>
            <i class="fa-solid fa-chevron-down text-xs transition-transform duration-200 group-open/details:rotate-180"></i>
          </summary>
          <div class="mt-2 ml-3 pl-7 space-y-1 border-l-2 border-slate-800">
            <RouterLink to="/admin/reports/overview" class="block px-4 py-2 text-sm text-slate-400 hover:text-white transition-colors" active-class="text-blue-400 font-medium">Overview</RouterLink>
            <RouterLink to="/admin/reports/date-range" class="block px-4 py-2 text-sm text-slate-400 hover:text-white transition-colors" active-class="text-blue-400 font-medium">Date Range</RouterLink>
            <RouterLink to="/admin/reports/month" class="block px-4 py-2 text-sm text-slate-400 hover:text-white transition-colors" active-class="text-blue-400 font-medium">Month</RouterLink>
            <RouterLink to="/admin/reports/year" class="block px-4 py-2 text-sm text-slate-400 hover:text-white transition-colors" active-class="text-blue-400 font-medium">Year</RouterLink>
          </div>
        </details>
        <div v-else class="flex justify-center py-2 text-purple-400 opacity-50"><i class="fa-solid fa-chart-pie"></i></div>
      </div>

      <div class="pt-4 space-y-1">
        <p v-if="!props.isCollapsed" class="px-3 py-2 text-xs font-bold text-slate-500 uppercase tracking-wider flex items-center gap-2">
          <span class="w-1 h-4 bg-green-500 rounded-full"></span> System
        </p>
        
        <RouterLink v-for="link in [
          { to: '/admin/system/users', icon: 'fa-users', text: 'Users' },
          { to: '/admin/system/departments', icon: 'fa-building', text: 'Departments' },
          { to: '/admin/system/categories', icon: 'fa-tags', text: 'Categories' },
          { to: '/admin/system/priorities', icon: 'fa-layer-group', text: 'Priorities' },
          { to: '/admin/system/status', icon: 'fa-list-check', text: 'Status' }
        ]" :key="link.to" :to="link.to" class="group flex items-center gap-3 px-3 py-3 rounded-xl text-sm font-medium hover:bg-slate-800/50 transition-all duration-200" :class="{ 'justify-center': props.isCollapsed }" active-class="bg-blue-600 text-white shadow-lg shadow-blue-500/20">
          <div class="w-10 h-10 rounded-lg bg-slate-800/50 group-hover:bg-slate-700/50 flex items-center justify-center transition-colors">
            <i :class="['fa-solid', link.icon, 'text-lg group-hover:scale-110 transition-transform']"></i>
          </div>
          <span v-if="!props.isCollapsed" class="flex-1">{{ link.text }}</span>
        </RouterLink>
      </div>
    </nav>

    <div class="border-t border-slate-800/50 shrink-0 relative bg-slate-900/50 backdrop-blur-sm p-4">
      <button @click="toggleProfileMenu" class="w-full flex items-center gap-3 hover:bg-slate-800/50 p-3 rounded-xl transition-all duration-200 group" :class="{ 'justify-center': props.isCollapsed }">
        <div class="relative shrink-0">
          <div class="w-12 h-12 rounded-xl bg-gradient-to-br from-blue-500 to-purple-500 flex items-center justify-center text-white font-bold ring-2 ring-slate-800 group-hover:ring-blue-500 transition-all shadow-lg">
            {{ useData.name.charAt(0).toUpperCase() }}
          </div>
          <div class="absolute -bottom-1 -right-1 w-4 h-4 bg-green-500 rounded-full border-2 border-slate-900"></div>
        </div>
        <div v-if="!props.isCollapsed" class="text-sm flex-1 text-left">
          <p class="text-white font-semibold truncate">{{ useData.name }}</p>
          <p class="text-xs text-slate-400">{{ useData.role }}</p>
        </div>
        <i v-if="!props.isCollapsed" class="fa-solid fa-chevron-up text-xs text-slate-500 transition-transform duration-200" :class="{ 'rotate-180': showProfileMenu }"></i>
      </button>

      <Transition enter-active-class="transition duration-200" enter-from-class="opacity-0 translate-y-2">
        <div v-if="showProfileMenu" :class="['absolute bottom-full mb-3 bg-slate-800 rounded-xl shadow-2xl border border-slate-700/50 z-50 overflow-hidden', props.isCollapsed ? 'left-full ml-3 w-48' : 'left-4 right-4']">
          <div class="p-2 space-y-1">
            <RouterLink to="/admin/profile" @click="showProfileMenu = false" class="flex items-center gap-3 px-4 py-3 hover:bg-slate-700/50 rounded-lg text-sm text-white transition-all"><i class="fa-solid fa-user text-blue-400 w-5"></i> Edit Profile</RouterLink>
            <button @click="handleLogout" class="w-full flex items-center gap-3 px-4 py-3 hover:bg-red-500/10 rounded-lg text-sm text-white transition-all text-left"><i class="fa-solid fa-arrow-right-from-bracket text-red-400 w-5"></i> Logout</button>
          </div>
        </div>
      </Transition>
    </div>
  </aside>
</template>

<style scoped>
.custom-scrollbar::-webkit-scrollbar { width: 4px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: rgba(148, 163, 184, 0.3); border-radius: 10px; }
</style>