<template>
  <div class="flex-1 overflow-auto p-4 md:p-6 lg:p-8 bg-gradient-to-br from-gray-50 to-gray-100 min-h-screen">
    <div class="max-w-[1920px] mx-auto space-y-6">
      
      <!-- Loading State -->
      <div v-if="loading" class="flex flex-col items-center justify-center min-h-[60vh] gap-4">
        <div class="relative">
          <div class="w-20 h-20 border-4 border-blue-200 border-t-blue-600 rounded-full animate-spin"></div>
          <div class="absolute inset-0 flex items-center justify-center">
            <i class="fa-solid fa-chart-line text-blue-600 text-2xl"></i>
          </div>
        </div>
        <p class="text-gray-600 font-semibold text-lg">Loading Dashboard...</p>
        <p class="text-gray-400 text-sm">กำลังโหลดข้อมูล</p>
      </div>

      <!-- Dashboard Content -->
      <div v-else-if="dashboardData" class="space-y-6">
        
        <!-- Header Section -->
        <div class="bg-white p-6 md:p-8 rounded-2xl shadow-lg border border-gray-100">
          <div class="flex flex-col md:flex-row items-start md:items-center justify-between gap-4">
            <div>
              <h1 class="text-3xl md:text-4xl font-bold text-gray-900 flex items-center gap-3">
                <span class="w-2 h-10 bg-gradient-to-b from-blue-500 to-blue-600 rounded-full"></span>
                Dashboard
              </h1>
              <p class="text-gray-500 mt-2 text-sm flex items-center gap-2">
                <i class="fa-solid fa-calendar text-blue-500"></i>
                ภาพรวมระบบ HelpDesk ปี 2026
              </p>
            </div>
            
            <div class="flex items-center gap-3">
              <button 
                @click="fetchDashboard('2026')"
                class="group px-4 py-2.5 bg-gradient-to-r from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800 text-white rounded-xl font-semibold text-sm shadow-md hover:shadow-lg transition-all transform hover:-translate-y-0.5"
              >
                <i class="fa-solid fa-rotate mr-2 group-hover:rotate-180 transition-transform duration-500"></i>
                Refresh
              </button>
              
              <div class="hidden md:flex items-center gap-2 px-4 py-2.5 bg-green-50 border border-green-200 rounded-xl">
                <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
                <span class="text-green-700 font-semibold text-sm">Live</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Summary Cards -->
        <SummaryCards :data="dashboardData.summary" />

        <!-- Charts Grid - 2 Columns on Large Screens -->
        <div class="grid grid-cols-1 xl:grid-cols-2 gap-6">
          
          <!-- Department Chart -->
          <div class="bg-white rounded-2xl shadow-lg border border-gray-100 overflow-hidden hover:shadow-xl transition-shadow duration-300">
            <div class="px-6 py-5 border-b border-gray-100 bg-gradient-to-r from-gray-50 to-white">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="font-bold text-gray-900 text-lg flex items-center gap-2">
                    <div class="w-10 h-10 bg-indigo-100 rounded-xl flex items-center justify-center">
                      <i class="fa-solid fa-building text-indigo-600"></i>
                    </div>
                    Tickets by Department
                  </h3>
                  <p class="text-sm text-gray-500 mt-1">แจกแจงตามแผนก</p>
                </div>
                <div class="w-3 h-3 bg-indigo-500 rounded-full"></div>
              </div>
            </div>
            <div class="p-6">
              <div class="h-[400px]">
                <ChartBox 
                  :series="charts.department.series"
                  :labels="charts.department.labels"
                  type="bar"
                  color="#6366f1"
                  
                />
              </div>
            </div>
          </div>

          <!-- Trend Chart -->
          <div class="bg-white rounded-2xl shadow-lg border border-gray-100 overflow-hidden hover:shadow-xl transition-shadow duration-300">
            <div class="px-6 py-5 border-b border-gray-100 bg-gradient-to-r from-gray-50 to-white">
              <div class="flex items-center justify-between">
                <div>
                  <h3 class="font-bold text-gray-900 text-lg flex items-center gap-2">
                    <div class="w-10 h-10 bg-sky-100 rounded-xl flex items-center justify-center">
                      <i class="fa-solid fa-chart-line text-sky-600"></i>
                    </div>
                    Daily Activity Trend
                  </h3>
                  <p class="text-sm text-gray-500 mt-1">แนวโน้มรายวัน</p>
                </div>
                <div class="w-3 h-3 bg-sky-500 rounded-full"></div>
              </div>
            </div>
            <div class="p-6">
              <div class="h-[400px]">
                <ChartBox 
                  :series="charts.trend.series"
                  :labels="charts.trend.labels"
                  type="area"
                  color="#0ea5e9"
                />
              </div>
            </div>
          </div>

        </div>

        <!-- Category Donut Chart - Full Width -->
        <div class="bg-white rounded-2xl shadow-lg border border-gray-100 overflow-hidden hover:shadow-xl transition-shadow duration-300">
          <div class="px-6 py-5 border-b border-gray-100 bg-gradient-to-r from-gray-50 to-white">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="font-bold text-gray-900 text-lg flex items-center gap-2">
                  <div class="w-10 h-10 bg-purple-100 rounded-xl flex items-center justify-center">
                    <i class="fa-solid fa-chart-pie text-purple-600"></i>
                  </div>
                  Issues Category Breakdown
                </h3>
                <p class="text-sm text-gray-500 mt-1">สัดส่วนประเภทปัญหา</p>
              </div>
              <div class="flex items-center gap-2">
                <div class="w-3 h-3 bg-purple-500 rounded-full"></div>
                <span class="text-xs font-semibold text-gray-500">
                  {{ charts.category.series.reduce((a, b) => a + b, 0) }} Total
                </span>
              </div>
            </div>
          </div>
          <div class="p-6 md:p-8">
            <apexchart 
              type="donut" 
              height="450" 
              :options="donutChartOptions" 
              :series="charts.category.series" 
            />
          </div>
        </div>

      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, computed  , defineAsyncComponent} from 'vue';
import { useDashboard } from '@/composables/dashboard/useDashboard';
import SummaryCards from '@/components/admin/dashboard/SummaryCards.vue';
import ChartBox from '@/components/admin/dashboard/ChartBox.vue';
const apexchart = defineAsyncComponent(() => import('vue3-apexcharts'));
const { dashboardData, loading, fetchDashboard, charts } = useDashboard();

// Donut Chart Options
const donutChartOptions = computed(() => ({
  labels: charts.value.category.labels,
  colors: ['#6366f1', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4'],
  plotOptions: { 
    pie: { 
      donut: { 
        size: '70%',
        labels: {
          show: true,
          total: {
            show: true,
            label: 'Total Issues',
            fontSize: '18px',
            fontWeight: 600,
            color: '#374151'
          },
          value: {
            fontSize: '32px',
            fontWeight: 700,
            color: '#111827'
          }
        }
      } 
    } 
  },
  legend: { 
    position: 'bottom',
    fontSize: '14px',
    fontWeight: 500,
    markers: {
      width: 12,
      height: 12,
      radius: 6
    },
    itemMargin: {
      horizontal: 12,
      vertical: 10
    }
  },
  dataLabels: {
    enabled: true,
    style: {
      fontSize: '13px',
      fontWeight: 600
    },
    dropShadow: {
      enabled: false
    }
  },
  tooltip: {
    y: {
      formatter: function(value) {
        return value + " tickets"
      }
    }
  },
  chart: {
    animations: {
      enabled: true,
      speed: 800,
      animateGradually: {
        enabled: true,
        delay: 150
      }
    }
  }
}));

onMounted(() => fetchDashboard("2026"));
</script>