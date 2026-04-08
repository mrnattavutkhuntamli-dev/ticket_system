<template>
  <div class="flex-1 overflow-auto p-4 md:p-8 bg-gradient-to-br from-slate-50 via-blue-50/30 to-indigo-50/20 min-h-screen">
    <div class="max-w-[1600px] mx-auto">
      
      <!-- Header Section -->
      <div class="mb-8 animate-fade-in">
        <h1 class="text-3xl md:text-4xl font-black text-gray-800 mb-2 flex items-center gap-3">
          <div class="w-12 h-12 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-2xl flex items-center justify-center shadow-lg shadow-blue-200 rotate-3 hover:rotate-0 transition-transform">
            <i class="fa-solid fa-chart-pie text-white text-xl"></i>
          </div>
          รายงานสรุปผล
        </h1>
        <p class="text-gray-500 text-sm font-medium ml-1">ติดตามและวิเคราะห์ข้อมูล Ticket ทั้งหมด</p>
      </div>

      <!-- Filter Card with Glass Effect -->
      <div class="bg-white/80 backdrop-blur-xl p-6 md:p-8 rounded-3xl shadow-xl shadow-gray-200/50 border border-white/60 mb-8 font-noto hover:shadow-2xl hover:shadow-blue-200/30 transition-all duration-300">
        <div class="flex items-center gap-2 mb-5">
          <div class="w-1 h-6 bg-gradient-to-b from-blue-500 to-indigo-600 rounded-full"></div>
          <h2 class="text-lg font-bold text-gray-700">ตัวกรองข้อมูล</h2>
        </div>
        
        <div class="flex flex-col md:flex-row gap-4 items-end text-indent-0">
          <div class="w-full md:w-56">
            <label class="block text-xs font-bold text-gray-600 mb-2 flex items-center gap-2">
              <i class="fa-solid fa-calendar-days text-blue-500"></i>
              เดือน
            </label>
            <select v-model="filters.Month" class="w-full border-2 border-gray-200 rounded-xl px-4 py-3 text-sm focus:ring-4 focus:ring-blue-100 focus:border-blue-500 outline-none bg-white transition-all hover:border-gray-300 shadow-sm">
              <option v-for="m in monthNames" :key="m.value" :value="m.value">{{ m.label }}</option>
            </select>
          </div>
          
          <div class="w-full md:w-40">
            <label class="block text-xs font-bold text-gray-600 mb-2 flex items-center gap-2">
              <i class="fa-solid fa-calendar text-blue-500"></i>
              ปี
            </label>
            <select v-model="filters.Year" class="w-full border-2 border-gray-200 rounded-xl px-4 py-3 text-sm focus:ring-4 focus:ring-blue-100 focus:border-blue-500 outline-none bg-white transition-all hover:border-gray-300 shadow-sm">
              <option v-for="y in yearOptions" :key="y" :value="y">{{ y }}</option>
            </select>
          </div>
          
          <button @click="onSearch" :disabled="isloading" 
            class="bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 text-white px-8 py-3 rounded-xl text-sm font-bold transition-all flex items-center gap-3 disabled:opacity-50 disabled:cursor-not-allowed active:scale-95 shadow-lg shadow-blue-300/50 hover:shadow-xl hover:shadow-blue-400/50 group">
            <i v-if="isloading" class="fa-solid fa-circle-notch fa-spin text-lg"></i>
            <i v-else class="fa-solid fa-magnifying-glass text-base group-hover:scale-110 transition-transform"></i>
            <span>แสดงข้อมูล</span>
          </button>
        </div>
      </div>

      <!-- Summary Cards with Gradient -->
      <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4 mb-8">
        <div v-for="(val, label, index) in summaryCards" :key="label" 
          class="group bg-white/90 backdrop-blur-sm p-5 rounded-2xl border-2 border-gray-100 shadow-md hover:shadow-2xl hover:scale-105 hover:-translate-y-1 transition-all duration-300 cursor-pointer overflow-hidden relative"
          :style="{ animationDelay: `${index * 50}ms` }"
          style="animation: slideUp 0.5s ease-out forwards;">
          
          <!-- Background gradient effect -->
          <div class="absolute inset-0 bg-gradient-to-br opacity-0 group-hover:opacity-100 transition-opacity duration-300"
            :class="getCardGradient(label)"></div>
          
          <div class="relative z-10">
            <div class="flex items-center justify-between mb-2">
              <p class="text-[10px] font-bold text-gray-500 uppercase tracking-wider">{{ label }}</p>
              <div class="w-8 h-8 rounded-lg flex items-center justify-center transition-all duration-300 group-hover:scale-110"
                :class="getCardIconBg(label)">
                <i :class="getCardIcon(label)" class="text-xs"></i>
              </div>
            </div>
            <p class="text-3xl font-black text-gray-800 group-hover:text-white transition-colors">{{ val }}</p>
          </div>
        </div>
      </div>

      <!-- Main Table Card -->
      <div class="bg-white/90 backdrop-blur-xl rounded-3xl shadow-2xl shadow-gray-300/50 border border-white/60 overflow-hidden text-indent-0">
        
        <!-- Table Header -->
        <div class="px-6 md:px-8 py-6 border-b border-gray-100 bg-gradient-to-r from-blue-50/50 to-indigo-50/50 backdrop-blur-md">
          <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
            <h3 class="font-black text-xl text-gray-800 flex items-center gap-3">
              <div class="w-10 h-10 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-xl flex items-center justify-center shadow-lg">
                <i class="fa-solid fa-chart-line text-white"></i>
              </div>
              <span>สรุปรายงาน {{ monthLabel }} {{ filters.Year }}</span>
            </h3>
            <div class="flex items-center gap-3">
              <span class="bg-gradient-to-r from-blue-500 to-indigo-600 text-white px-5 py-2.5 rounded-full text-xs font-bold shadow-lg shadow-blue-200 flex items-center gap-2">
                <i class="fa-solid fa-database"></i>
                ทั้งหมด {{ pagination.totalRecords }} รายการ
              </span>
            </div>
          </div>
        </div>
        
        <!-- Table Content -->
        <div class="overflow-x-auto">
          <table class="w-full text-left min-w-[1400px]">
            <thead class="bg-gradient-to-r from-gray-50 to-slate-50 text-[10px] font-black text-gray-600 uppercase tracking-wide border-b-2 border-gray-200">
              <tr>
                <th class="px-4 py-4 w-[120px]">
                  <div class="flex items-center gap-1.5">
                    <i class="fa-solid fa-calendar-day text-blue-500 text-xs"></i>
                    <span>วันที่</span>
                  </div>
                </th>
                <th class="px-4 py-4 w-[80px]">
                  <div class="flex items-center gap-1.5">
                    <i class="fa-solid fa-ticket text-indigo-500 text-xs"></i>
                    <span>Ticket</span>
                  </div>
                </th>
                <th class="px-4 py-4 w-[240px]">
                  <div class="flex items-center gap-1.5">
                    <i class="fa-solid fa-file-lines text-purple-500 text-xs"></i>
                    <span>รายละเอียด</span>
                  </div>
                </th>
                <th class="px-4 py-4 w-[140px]">
                  <div class="flex items-center gap-1.5">
                    <i class="fa-solid fa-user text-cyan-500 text-xs"></i>
                    <span>ผู้แจ้ง</span>
                  </div>
                </th>
                <th class="px-4 py-4 w-[140px]">
                  <div class="flex items-center gap-1.5">
                    <i class="fa-solid fa-user-gear text-pink-500 text-xs"></i>
                    <span>ช่างซ่อม</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center w-[100px]">
                  <div class="flex items-center justify-center gap-1.5">
                    <i class="fa-solid fa-flag text-orange-500 text-xs"></i>
                    <span>ความสำคัญ</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center w-[140px]">
                  <div class="flex items-center justify-center gap-1.5">
                    <i class="fa-solid fa-clock text-amber-500 text-xs"></i>
                    <span>Lead Time</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center w-[130px]">
                  <div class="flex items-center justify-center gap-1.5">
                    <i class="fa-solid fa-calendar-check text-emerald-500 text-xs"></i>
                    <span>วันที่เสร็จ</span>
                  </div>
                </th>
                <th class="px-4 py-4 text-center w-[120px]">
                  <div class="flex items-center justify-center gap-1.5">
                    <i class="fa-solid fa-circle-info text-green-500 text-xs"></i>
                    <span>สถานะ</span>
                  </div>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
              <!-- Empty State -->
              <tr v-if="reportData.length === 0" class="text-center">
                <td colspan="9" class="py-32">
                  <div class="flex flex-col items-center text-gray-300">
                    <div class="w-24 h-24 bg-gradient-to-br from-gray-100 to-gray-200 rounded-3xl flex items-center justify-center mb-5 shadow-inner">
                      <i class="fa-solid fa-folder-open text-6xl opacity-30"></i>
                    </div>
                    <p class="text-base font-bold text-gray-400 mb-1">ไม่พบข้อมูลรายงาน</p>
                    <p class="text-sm text-gray-300">ลองเปลี่ยนเงื่อนไขการค้นหาใหม่</p>
                  </div>
                </td>
              </tr>
              
              <!-- Data Rows -->
              <tr v-for="(ticket, idx) in reportData" :key="ticket.ID" 
                class="hover:bg-gradient-to-r hover:from-blue-50/50 hover:to-indigo-50/30 transition-all duration-200 group cursor-pointer"
                :style="{ animationDelay: `${idx * 30}ms` }"
                style="animation: fadeIn 0.4s ease-out forwards;">
                
                <!-- วันที่ -->
                <td class="px-4 py-4">
                  <div class="flex flex-col gap-1">
                    <div class="text-xs font-bold text-gray-700 flex items-center gap-1.5 whitespace-nowrap">
                      <i class="fa-regular fa-calendar-plus text-blue-500 text-[10px]"></i>
                      {{ ticket.created_at ? new Date(ticket.created_at).toLocaleDateString('th-TH', { day: '2-digit', month: 'short', year: '2-digit' }) : '-' }}
                    </div>
                    <div class="text-[9px] text-gray-400 font-medium">
                      {{ ticket.created_at ? new Date(ticket.created_at).toLocaleTimeString('th-TH', { hour: '2-digit', minute: '2-digit' }) : '' }} น.
                    </div>
                  </div>
                </td>
                
                <!-- Ticket ID -->
                <td class="px-4 py-4">
                  <span class="font-mono text-xs font-black bg-gradient-to-r from-blue-600 to-indigo-600 bg-clip-text text-transparent">
                    #{{ ticket.id }}
                  </span>
                </td>
                
                <!-- รายละเอียด -->
                <td class="px-4 py-4">
                  <div class="space-y-1">
                    <div class="text-xs font-bold text-gray-800 leading-tight group-hover:text-blue-700 transition-colors line-clamp-1">
                      {{ ticket.title }}
                    </div>
                    <div class="text-[10px] text-gray-600 font-medium line-clamp-1">
                      {{ ticket.description || '-' }}
                    </div>
                    <span class="text-[9px] px-2 py-0.5 bg-gray-100 text-gray-600 rounded-md font-semibold uppercase inline-block">
                      {{ ticket.category_name || '-' }}
                    </span>
                  </div>
                </td>
                
                <!-- ผู้แจ้ง -->
                <td class="px-4 py-4">
                  <div class="flex items-center gap-2">
                    <div class="w-9 h-9 bg-gradient-to-br from-blue-400 to-indigo-500 rounded-lg flex items-center justify-center text-white font-bold text-xs shadow-md flex-shrink-0">
                      {{ (ticket.user_name || 'A').charAt(0).toUpperCase() }}
                    </div>
                    <div class="min-w-0 flex-1">
                      <div class="text-xs font-bold text-gray-700 truncate">{{ ticket.user_name || 'Anonymous' }}</div>
                      <div class="text-[9px] text-gray-400 font-semibold truncate">{{ ticket.user_department_name || '-' }}</div>
                    </div>
                  </div>
                </td>
                
                <!-- ช่างซ่อม -->
                <td class="px-4 py-4">
                  <div class="flex items-center gap-2">
                    <div class="w-9 h-9 bg-gradient-to-br from-pink-400 to-rose-500 rounded-lg flex items-center justify-center text-white font-bold text-xs shadow-md flex-shrink-0">
                      {{ (ticket.assignee_name || 'N').charAt(0).toUpperCase() }}
                    </div>
                    <div class="min-w-0 flex-1">
                      <div class="text-xs font-bold text-gray-700 truncate">{{ ticket.assignee_name || 'ยังไม่มอบหมาย' }}</div>
                      <div class="text-[9px] text-gray-400 font-semibold truncate">{{ ticket.assignee_department_name || '-' }}</div>
                    </div>
                  </div>
                </td>

                <!-- ความสำคัญ -->
                <td class="px-4 py-4 text-center">
                  <span :class="getPriorityStyle(ticket.priority_name)" 
                    class="px-2.5 py-1 rounded-lg text-[9px] font-black uppercase border-2 tracking-wide inline-flex items-center gap-1 shadow-sm hover:shadow-md transition-all whitespace-nowrap">
                    <i :class="getPriorityIcon(ticket.priority_name)" class="text-[8px]"></i>
                    {{ ticket.priority_name || 'N/A' }}
                  </span>
                </td>
                
                <!-- Lead Time -->
                <td class="px-4 py-4">
                  <div class="flex flex-col items-center gap-1">
                    <span :class="getDurationStyle(ticket.created_at, ticket.closed_at)" 
                      class="text-[10px] font-black px-2 py-1 rounded-lg whitespace-nowrap">
                      <i class="fa-solid fa-hourglass-half text-[8px] mr-1"></i>
                      {{ getDuration(ticket.created_at, ticket.closed_at).text }}
                    </span>
                    <span v-if="!ticket.closed_at" class="text-[8px] text-orange-500 font-bold animate-pulse">
                      กำลังดำเนินการ
                    </span>
                  </div>
                </td>
                
                <!-- วันที่เสร็จสิ้น -->
                <td class="px-4 py-4">
                  <div v-if="ticket.closed_at" class="flex flex-col items-center gap-1">
                    <div class="text-xs font-bold text-gray-700 whitespace-nowrap">
                      {{ new Date(ticket.closed_at).toLocaleDateString('th-TH', { day: '2-digit', month: 'short' }) }}
                    </div>
                    <div class="text-[9px] text-gray-400 font-medium whitespace-nowrap">
                      {{ new Date(ticket.closed_at).toLocaleTimeString('th-TH', { hour: '2-digit', minute: '2-digit' }) }} น.
                    </div>
                  </div>
                  <div v-else class="text-center">
                    <span class="text-[10px] text-gray-300 font-semibold px-2 py-1 bg-gray-50 rounded-md">
                      รอปิดงาน
                    </span>
                  </div>
                </td>
                
                <!-- สถานะ -->
                <td class="px-4 py-4 text-center">
                  <span class="px-3 py-1.5 inline-flex items-center gap-1.5 rounded-xl text-[10px] font-bold text-white shadow-lg transition-all group-hover:scale-105 hover:shadow-xl whitespace-nowrap" 
                        :style="{ backgroundColor: ticket.status_color || '#cbd5e1' }">
                    <i :class="ticket.status_icon || 'fa-solid fa-tag'" class="text-[8px]"></i>
                    {{ ticket.status_name || 'Unknown' }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination -->
        <div class="px-6 md:px-8 py-6 border-t-2 border-gray-100 bg-gradient-to-r from-gray-50/50 to-slate-50/50">
          <div class="flex flex-col md:flex-row justify-between items-center gap-4">
            <p class="text-xs text-gray-500 font-bold flex items-center gap-2">
              <i class="fa-solid fa-file-lines text-blue-500"></i>
              หน้า {{ pagination.currentPage }} จากทั้งหมด {{ pagination.totalPages }} หน้า
            </p>
            <div class="flex gap-2 flex-wrap justify-center">
              <button v-for="p in totalPagesArray" :key="p" @click="changePage(p)"
                :class="pagination.currentPage === p 
                  ? 'bg-gradient-to-r from-blue-600 to-indigo-600 text-white shadow-lg shadow-blue-300/50 scale-110' 
                  : 'bg-white text-gray-600 border-2 border-gray-200 hover:border-blue-400 hover:text-blue-600 hover:shadow-md'"
                class="w-10 h-10 rounded-xl flex items-center justify-center text-sm font-black transition-all">
                {{ p }}
              </button>
            </div>
          </div>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup>
import { computed, onMounted } from 'vue';
import { getMonthAndYear } from '@/composables/reports/getMonth_and_Year';

const { 
  isloading, reportData, summaryCounts, filters, 
  pagination, totalPagesArray, monthNames, 
  yearOptions, monthLabel, fetchReport 
} = getMonthAndYear();

const summaryCards = computed(() => ({
    'ทั้งหมด': pagination.value.totalRecords || 0,
    'Open': summaryCounts.value.open || 0,
    'In Progress': summaryCounts.value.in_progress || 0,
    'Resolved': summaryCounts.value.resolved || 0,
    'Closed': summaryCounts.value.closed || 0,
    'On Hold': summaryCounts.value.on_hold || 0,
}));

const getCardGradient = (label) => {
  const gradients = {
    'ทั้งหมด': 'from-blue-400/20 to-indigo-500/20',
    'Open': 'from-sky-400/20 to-cyan-500/20',
    'In Progress': 'from-amber-400/20 to-orange-500/20',
    'Resolved': 'from-emerald-400/20 to-green-500/20',
    'Closed': 'from-gray-400/20 to-slate-500/20',
    'On Hold': 'from-purple-400/20 to-pink-500/20'
  };
  return gradients[label] || 'from-gray-400/20 to-gray-500/20';
};

const getCardIconBg = (label) => {
  const styles = {
    'ทั้งหมด': 'bg-blue-100 text-blue-600',
    'Open': 'bg-sky-100 text-sky-600',
    'In Progress': 'bg-amber-100 text-amber-600',
    'Resolved': 'bg-emerald-100 text-emerald-600',
    'Closed': 'bg-gray-100 text-gray-600',
    'On Hold': 'bg-purple-100 text-purple-600'
  };
  return styles[label] || 'bg-gray-100 text-gray-600';
};

const getCardIcon = (label) => {
  const icons = {
    'ทั้งหมด': 'fa-solid fa-database',
    'Open': 'fa-solid fa-folder-open',
    'In Progress': 'fa-solid fa-spinner',
    'Resolved': 'fa-solid fa-check-circle',
    'Closed': 'fa-solid fa-lock',
    'On Hold': 'fa-solid fa-pause-circle'
  };
  return icons[label] || 'fa-solid fa-tag';
};

const getPriorityStyle = (name) => {
  const p = name?.toLowerCase();
  if (p === 'high') return 'bg-red-50 text-red-600 border-red-300 hover:bg-red-100';
  if (p === 'medium') return 'bg-yellow-50 text-yellow-600 border-yellow-300 hover:bg-yellow-100';
  return 'bg-green-50 text-green-600 border-green-300 hover:bg-green-100';
};

const getPriorityIcon = (name) => {
  const p = name?.toLowerCase();
  if (p === 'high') return 'fa-solid fa-arrow-up';
  if (p === 'medium') return 'fa-solid fa-minus';
  return 'fa-solid fa-arrow-down';
};

// Logic สำหรับวิเคราะห์ระยะเวลา (SLA/Lead Time)
const getDuration = (start, end) => {
  if (!start) return { text: '-', hours: 0 };
  const startTime = new Date(start);
  const endTime = end ? new Date(end) : new Date();
  const diffInMs = endTime - startTime;
  const hours = Math.floor(diffInMs / (1000 * 60 * 60));
  const days = Math.floor(hours / 24);
  return { 
    text: days > 0 ? `${days} วัน ${hours % 24} ชม.` : `${hours} ชม.`,
    hours: hours 
  };
};

const getDurationStyle = (start, end) => {
  const duration = getDuration(start, end);
  if (!end) { // ถ้างานยังไม่เสร็จ
    if (duration.hours > 48) return 'bg-red-50 text-red-600 border border-red-200';
    if (duration.hours > 24) return 'bg-orange-50 text-orange-600 border border-orange-200';
    return 'bg-blue-50 text-blue-600 border border-blue-200';
  }
  return 'bg-emerald-50 text-emerald-600 border border-emerald-200';
};

const onSearch = () => {
  pagination.value.currentPage = 1;
  fetchReport();
};

const changePage = (p) => {
  pagination.value.currentPage = p;
  fetchReport();
};

onMounted(() => fetchReport());
</script>

<style scoped>
@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

.animate-fade-in {
  animation: fadeIn 0.6s ease-out;
}

/* Custom scrollbar for table */
.overflow-x-auto::-webkit-scrollbar {
  height: 8px;
}

.overflow-x-auto::-webkit-scrollbar-track {
  background: #f1f5f9;
  border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb {
  background: linear-gradient(to right, #3b82f6, #6366f1);
  border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb:hover {
  background: linear-gradient(to right, #2563eb, #4f46e5);
}
</style>