<template>
  <div class="p-6 bg-gradient-to-br from-slate-50 to-slate-100 min-h-screen">
    <!-- Header Section -->
    <div class="flex flex-col md:flex-row justify-between items-start md:items-center mb-8 gap-4">
      <div>
        <h1 class="text-3xl font-bold text-slate-800 mb-1">ภาพรวมผลการทำงาน</h1>
        <p class="text-slate-500 text-sm flex items-center gap-2">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
          </svg>
          สรุปกิจกรรมการจัดการตั๋วของคุณ
        </p>
      </div>
      <select 
        @change="e => fetchAnalytics(e.target.value)"
        class="bg-white border border-slate-300 rounded-xl px-5 py-2.5 text-sm font-medium text-slate-700 shadow-sm hover:bg-slate-50 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:border-transparent transition-all cursor-pointer"
      >
        <option value="2026">ปี 2026</option>
        <option value="2025">ปี 2025</option>
      </select>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex flex-col justify-center items-center h-64">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-slate-200 border-t-indigo-600"></div>
      <p class="text-slate-500 mt-4 text-sm">กำลังโหลดข้อมูล...</p>
    </div>

    <!-- Main Content -->
    <div v-else-if="analytics" class="space-y-6">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        <StatCard 
          title="ตั๋วที่แก้ไขแล้ว" 
          :value="analytics.summary.tickets_solved" 
          color="text-emerald-600"
          bgColor="bg-emerald-50"
          icon="✓"
        />
       
        <StatCard 
          title="ตั๋วเร่งด่วน" 
          :value="analytics.summary.critical_count" 
          color="text-rose-600"
          bgColor="bg-rose-50"
          icon="⚠"
        />
        <StatCard 
          title="คะแนนความพึงพอใจ" 
          :value="analytics.summary.satisfaction_rate" 
          unit="/ 5" 
          color="text-amber-500"
          bgColor="bg-amber-50"
          icon="★"
        />
      </div>

      <!-- Charts Section -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Line Chart -->
        <div class="lg:col-span-2 bg-white p-7 rounded-2xl shadow-md hover:shadow-lg transition-shadow border border-slate-200">
          <div class="flex items-center justify-between mb-5">
            <h3 class="font-bold text-slate-800 text-lg flex items-center gap-2">
              <span class="w-1 h-6 bg-indigo-600 rounded-full"></span>
              แนวโน้มตั๋วรายวัน
            </h3>
            <span class="text-xs text-slate-400 bg-slate-50 px-3 py-1 rounded-full">Daily Trend</span>
          </div>
          <div class="h-[300px]">
            <TicketLineChart :data="lineChartData" />
          </div>
        </div>

        <!-- Doughnut Chart -->
        <div class="bg-white p-7 rounded-2xl shadow-md hover:shadow-lg transition-shadow border border-slate-200">
          <div class="flex items-center justify-between mb-5">
            <h3 class="font-bold text-slate-800 text-lg flex items-center gap-2">
              <span class="w-1 h-6 bg-purple-600 rounded-full"></span>
              หัวข้อตั๋ว
            </h3>
            <span class="text-xs text-slate-400 bg-slate-50 px-3 py-1 rounded-full">Categories</span>
          </div>
          <div class="h-[220px] flex items-center justify-center">
            <DoughnutChart :data="doughnutData" />
          </div>
          <div class="mt-8 space-y-3 pt-6 border-t border-slate-100">
            <div 
              v-for="(cat, index) in analytics.category_stats" 
              :key="cat.name" 
              class="flex items-center justify-between text-sm group hover:bg-slate-50 p-2 rounded-lg transition-colors"
            >
              <div class="flex items-center gap-2">
                <span 
                  class="w-3 h-3 rounded-full" 
                  :style="{ backgroundColor: getCategoryColor(index) }"
                ></span>
                <span class="text-slate-600 group-hover:text-slate-800 transition-colors">{{ cat.name }}</span>
              </div>
              <span class="font-semibold text-slate-700 bg-slate-100 px-2.5 py-0.5 rounded-md">
                {{ cat.percentage.toFixed(0) }}%
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="flex flex-col items-center justify-center h-64 text-slate-400">
      <svg class="w-16 h-16 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
      </svg>
      <p class="text-sm">ไม่พบข้อมูล</p>
    </div>
  </div>
</template>

<script setup>
import { onMounted} from 'vue';
import { useDashboard } from '@/composables/us_/dashboard/useDashboard';
import TicketLineChart from '@/components/users/dashboard/TicketLineChart.vue';
import StatCard from '@/components/users/dashboard/StatCard.vue';
import DoughnutChart from '@/components/users/dashboard/DounghuntChart.vue';

const { analytics, loading, fetchAnalytics, lineChartData, doughnutData } = useDashboard();

// Helper function for category colors
const getCategoryColor = (index) => {
  const colors = [
    '#6366f1', // indigo
    '#8b5cf6', // purple
    '#ec4899', // pink
    '#f59e0b', // amber
    '#10b981', // emerald
    '#3b82f6', // blue
  ];
  return colors[index % colors.length];
};

onMounted(() => {
  fetchAnalytics('2026');
});
</script>