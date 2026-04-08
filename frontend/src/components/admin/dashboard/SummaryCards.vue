<template>
  <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 md:gap-6">
    
    <!-- Total Users Card -->
    <div class="group bg-white p-6 rounded-2xl shadow-md border border-gray-100 hover:shadow-xl transition-all duration-300 transform hover:-translate-y-1">
      <div class="flex items-center justify-between mb-4">
        <div class="w-14 h-14 bg-gradient-to-br from-blue-500 to-blue-600 rounded-xl flex items-center justify-center shadow-lg shadow-blue-500/30 group-hover:scale-110 transition-transform duration-300">
          <i class="fa-solid fa-users text-white text-2xl"></i>
        </div>
        <div class="w-10 h-10 bg-blue-50 rounded-lg flex items-center justify-center group-hover:bg-blue-100 transition-colors">
          <i class="fa-solid fa-arrow-trend-up text-blue-600 text-sm"></i>
        </div>
      </div>
      <div>
        <p class="text-xs text-gray-500 font-semibold uppercase tracking-wider mb-2">Total Users</p>
        <h3 class="text-3xl font-black text-gray-900 mb-1">{{ formatNumber(data.usercal_count) }}</h3>
        <div class="flex items-center gap-1 text-xs">
          <span class="text-green-600 font-semibold flex items-center gap-1">
            <i class="fa-solid fa-circle text-[6px]"></i>
            Active
          </span>
        </div>
      </div>
    </div>

    <!-- Solved Tickets Card -->
    <div class="group bg-white p-6 rounded-2xl shadow-md border border-gray-100 hover:shadow-xl transition-all duration-300 transform hover:-translate-y-1">
      <div class="flex items-center justify-between mb-4">
        <div class="w-14 h-14 bg-gradient-to-br from-green-500 to-green-600 rounded-xl flex items-center justify-center shadow-lg shadow-green-500/30 group-hover:scale-110 transition-transform duration-300">
          <i class="fa-solid fa-circle-check text-white text-2xl"></i>
        </div>
        <div class="w-10 h-10 bg-green-50 rounded-lg flex items-center justify-center group-hover:bg-green-100 transition-colors">
          <i class="fa-solid fa-check-double text-green-600 text-sm"></i>
        </div>
      </div>
      <div>
        <p class="text-xs text-gray-500 font-semibold uppercase tracking-wider mb-2">Solved Tickets</p>
        <h3 class="text-3xl font-black text-gray-900 mb-1">{{ formatNumber(data.tickets_solved) }}</h3>
        <div class="h-2 bg-green-100 rounded-full overflow-hidden mt-2">
          <div class="h-full bg-gradient-to-r from-green-500 to-green-600 rounded-full w-3/4 transition-all duration-1000"></div>
        </div>
      </div>
    </div>

    <!-- Avg Resolution Card -->
    <div class="group bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 p-6 rounded-2xl shadow-md border border-slate-700 hover:shadow-2xl hover:shadow-slate-900/50 transition-all duration-300 transform hover:-translate-y-1 relative overflow-hidden">
      <div class="absolute top-0 right-0 w-32 h-32 bg-gradient-to-br from-blue-500/10 to-purple-500/10 rounded-full blur-2xl"></div>
      <div class="relative">
        <div class="flex items-center justify-between mb-4">
          <div class="w-14 h-14 bg-white/10 backdrop-blur-sm rounded-xl flex items-center justify-center group-hover:bg-white/20 transition-colors border border-white/20">
            <i class="fa-solid fa-clock-rotate-left text-white text-2xl"></i>
          </div>
          <div class="w-10 h-10 bg-white/10 backdrop-blur-sm rounded-lg flex items-center justify-center">
            <i class="fa-solid fa-bolt text-yellow-400 text-sm"></i>
          </div>
        </div>
        <div>
          <p class="text-xs text-slate-400 font-semibold uppercase tracking-wider mb-2">Avg. Resolution Time</p>
          <h3 class="text-3xl font-black text-white mb-1">{{ data.avg_resolution_time }}</h3>
          <div class="flex items-center gap-2 mt-2">
            <div class="flex-1 h-1.5 bg-white/20 rounded-full overflow-hidden">
              <div class="h-full bg-gradient-to-r from-blue-400 to-purple-400 rounded-full w-2/3 animate-pulse"></div>
            </div>
            <span class="text-xs text-slate-400 font-semibold">Fast</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Critical Issues Card -->
    <div 
      :class="[
        'group p-6 rounded-2xl shadow-md border transition-all duration-300 transform hover:-translate-y-1 relative overflow-hidden',
        data.critical_count > 0 
          ? 'bg-gradient-to-br from-red-50 to-orange-50 border-red-200 hover:shadow-xl hover:shadow-red-500/20' 
          : 'bg-white border-gray-100 hover:shadow-xl'
      ]"
    >
      <!-- Alert Animation (only if critical > 0) -->
      <div v-if="data.critical_count > 0" class="absolute top-0 right-0 w-32 h-32 bg-red-500/5 rounded-full blur-2xl animate-pulse"></div>
      
      <div class="relative">
        <div class="flex items-center justify-between mb-4">
          <div 
            :class="[
              'w-14 h-14 rounded-xl flex items-center justify-center shadow-lg transition-all duration-300 group-hover:scale-110',
              data.critical_count > 0 
                ? 'bg-gradient-to-br from-red-500 to-red-600 shadow-red-500/30 animate-pulse' 
                : 'bg-gradient-to-br from-gray-400 to-gray-500 shadow-gray-500/30'
            ]"
          >
            <i 
              :class="[
                'text-white text-2xl',
                data.critical_count > 0 ? 'fa-solid fa-triangle-exclamation' : 'fa-solid fa-shield-check'
              ]"
            ></i>
          </div>
          <div 
            v-if="data.critical_count > 0"
            class="px-3 py-1.5 bg-red-100 rounded-lg border border-red-200 animate-pulse"
          >
            <span class="text-xs font-bold text-red-600 uppercase tracking-wide flex items-center gap-1">
              <span class="w-1.5 h-1.5 bg-red-500 rounded-full"></span>
              Alert
            </span>
          </div>
          <div 
            v-else
            class="w-10 h-10 bg-green-50 rounded-lg flex items-center justify-center"
          >
            <i class="fa-solid fa-check text-green-600 text-sm"></i>
          </div>
        </div>
        <div>
          <p class="text-xs text-gray-500 font-semibold uppercase tracking-wider mb-2">Critical Issues</p>
          <h3 
            :class="[
              'text-3xl font-black mb-1',
              data.critical_count > 0 ? 'text-red-600' : 'text-gray-900'
            ]"
          >
            {{ formatNumber(data.critical_count) }}
          </h3>
          <div v-if="data.critical_count > 0" class="flex items-center gap-2 mt-2 text-xs">
            <i class="fa-solid fa-bell text-red-500 animate-bounce"></i>
            <span class="text-red-600 font-semibold">Requires immediate attention</span>
          </div>
          <div v-else class="flex items-center gap-2 mt-2 text-xs">
            <i class="fa-solid fa-circle-check text-green-500"></i>
            <span class="text-green-600 font-semibold">All clear</span>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>

defineProps({ 
  data: {
    type: Object,
    required: true
  }
});

// Format number with commas
const formatNumber = (num) => {
  if (!num && num !== 0) return '0';
  return num.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',');
};
</script>