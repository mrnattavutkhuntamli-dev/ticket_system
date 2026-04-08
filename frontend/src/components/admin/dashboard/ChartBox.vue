<template>
  <div class="relative group">
    <!-- Chart Container -->
    <div class="bg-white rounded-2xl border border-gray-100 shadow-md hover:shadow-xl transition-all duration-300 overflow-hidden">
      
      <!-- Header Section -->
      <div class="px-6 py-4 border-b border-gray-100 bg-gradient-to-r from-gray-50/50 to-white">
        <div class="flex justify-between items-center">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-blue-100 to-blue-50 flex items-center justify-center">
              <i :class="getChartIcon(currentType)" class="text-blue-600 text-lg"></i>
            </div>
            <div>
              <h4 class="font-bold text-gray-900 text-base">{{ title }}</h4>
              <p class="text-xs text-gray-500 mt-0.5">{{ getChartDescription(currentType) }}</p>
            </div>
          </div>
          
          <!-- Chart Type Selector -->
          <div class="flex items-center gap-2 bg-gray-50 rounded-xl p-1 border border-gray-200">
            <button
              v-for="chartType in chartTypes"
              :key="chartType.value"
              @click="currentType = chartType.value"
              :class="[
                'relative px-3 py-2 rounded-lg text-xs font-semibold transition-all duration-200',
                currentType === chartType.value
                  ? 'bg-white text-blue-600 shadow-sm'
                  : 'text-gray-600 hover:text-gray-900 hover:bg-white/50'
              ]"
              :title="chartType.label"
            >
              <i :class="[chartType.icon, 'text-sm']"></i>
              <span class="ml-1.5 hidden sm:inline">{{ chartType.label }}</span>
              
              <!-- Active Indicator -->
              <span
                v-if="currentType === chartType.value"
                class="absolute -bottom-1 left-1/2 transform -translate-x-1/2 w-1 h-1 bg-blue-600 rounded-full"
              ></span>
            </button>
          </div>
        </div>
      </div>

      <!-- Chart Area -->
      <div class="p-6">
        <div class="h-[320px] relative">
          <!-- Loading Overlay (optional) -->
          <div v-if="isLoading" class="absolute inset-0 bg-white/80 backdrop-blur-sm flex items-center justify-center z-10 rounded-xl">
            <div class="flex flex-col items-center gap-2">
              <i class="fa-solid fa-spinner animate-spin text-2xl text-blue-600"></i>
              <span class="text-sm text-gray-600 font-medium">Loading chart...</span>
            </div>
          </div>

          <!-- Chart Component -->
          <apexchart 
            :type="currentType" 
            height="100%" 
            :options="chartOptions" 
            :series="series"
            class="transition-opacity duration-300"
            :class="{ 'opacity-50': isLoading }"
          />
        </div>

        <!-- Chart Stats Footer -->
        <div class="mt-4 pt-4 border-t border-gray-100 grid grid-cols-3 gap-4">
          <div class="text-center">
            <p class="text-xs text-gray-500 font-medium mb-1">Total</p>
            <p class="text-lg font-bold text-gray-900">{{ getTotalValue() }}</p>
          </div>
          <div class="text-center">
            <p class="text-xs text-gray-500 font-medium mb-1">Average</p>
            <p class="text-lg font-bold text-blue-600">{{ getAverageValue() }}</p>
          </div>
          <div class="text-center">
            <p class="text-xs text-gray-500 font-medium mb-1">Peak</p>
            <p class="text-lg font-bold text-green-600">{{ getMaxValue() }}</p>
          </div>
        </div>
      </div>

      <!-- Hover Indicator -->
      <div class="absolute top-0 right-0 w-2 h-full bg-gradient-to-b from-blue-500 to-purple-500 opacity-0 group-hover:opacity-100 transition-opacity duration-300 rounded-r-2xl"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, defineAsyncComponent } from 'vue';
const apexchart = defineAsyncComponent(() => import('vue3-apexcharts'));
const props = defineProps({
  title: {
    type: String,
    required: false,
    default:""
  },
  series: {
    type: Array,
    required: true
  },
  labels: {
    type: Array,
    required: true
  },
  type: {
    type: String,
    default: 'bar'
  },
  color: {
    type: String,
    default: '#3b82f6'
  },
  isLoading: {
    type: Boolean,
    default: false
  }
});

const currentType = ref(props.type);

// Chart type options
const chartTypes = [
  { value: 'bar', label: 'Bar', icon: 'fa-solid fa-chart-column' },
  { value: 'line', label: 'Line', icon: 'fa-solid fa-chart-line' },
  { value: 'area', label: 'Area', icon: 'fa-solid fa-chart-area' }
];

// Get icon based on chart type
const getChartIcon = (type) => {
  const icons = {
    bar: 'fa-solid fa-chart-column',
    line: 'fa-solid fa-chart-line',
    area: 'fa-solid fa-chart-area'
  };
  return icons[type] || 'fa-solid fa-chart-column';
};

// Get description based on chart type
const getChartDescription = (type) => {
  const descriptions = {
    bar: 'Comparison view',
    line: 'Trend analysis',
    area: 'Distribution view'
  };
  return descriptions[type] || 'Data visualization';
};

// Calculate stats
const getTotalValue = () => {
  if (!props.series || !props.series[0] || !props.series[0].data) return 0;
  const total = props.series[0].data.reduce((sum, val) => sum + (val || 0), 0);
  return total.toLocaleString();
};

const getAverageValue = () => {
  if (!props.series || !props.series[0] || !props.series[0].data) return 0;
  const data = props.series[0].data;
  const avg = data.reduce((sum, val) => sum + (val || 0), 0) / data.length;
  return Math.round(avg).toLocaleString();
};

const getMaxValue = () => {
  if (!props.series || !props.series[0] || !props.series[0].data) return 0;
  const max = Math.max(...props.series[0].data);
  return max.toLocaleString();
};

// Enhanced chart options
const chartOptions = computed(() => ({
  chart: { 
    toolbar: { 
      show: true,
      tools: {
        download: true,
        selection: false,
        zoom: false,
        zoomin: false,
        zoomout: false,
        pan: false,
        reset: false
      }
    },
    fontFamily: 'Inter, system-ui, sans-serif',
    animations: {
      enabled: true,
      speed: 800,
      animateGradually: {
        enabled: true,
        delay: 150
      }
    }
  },
  colors: [props.color],
  plotOptions: { 
    bar: { 
      borderRadius: 8,
      borderRadiusApplication: 'end',
      columnWidth: '60%',
      distributed: false,
      dataLabels: {
        position: 'top'
      }
    }
  },
  stroke: { 
    curve: 'smooth', 
    width: currentType.value === 'line' ? 3 : currentType.value === 'area' ? 2 : 0,
    lineCap: 'round'
  },
  fill: {
    type: currentType.value === 'area' ? 'gradient' : 'solid',
    gradient: { 
      shade: 'light',
      type: 'vertical',
      shadeIntensity: 0.5,
      opacityFrom: 0.7,
      opacityTo: 0.2,
      stops: [0, 100]
    }
  },
  xaxis: { 
    categories: props.labels,
    labels: {
      style: {
        colors: '#64748b',
        fontSize: '12px',
        fontWeight: 500
      }
    },
    axisBorder: {
      show: false
    },
    axisTicks: {
      show: false
    }
  },
  yaxis: {
    labels: {
      style: {
        colors: '#64748b',
        fontSize: '12px',
        fontWeight: 500
      },
      formatter: (value) => {
        return value ? Math.round(value).toLocaleString() : '0';
      }
    }
  },
  dataLabels: { 
    enabled: false 
  },
  grid: { 
    borderColor: '#f1f5f9',
    strokeDashArray: 3,
    xaxis: {
      lines: {
        show: false
      }
    },
    yaxis: {
      lines: {
        show: true
      }
    },
    padding: {
      top: 0,
      right: 0,
      bottom: 0,
      left: 10
    }
  },
  tooltip: {
    theme: 'light',
    style: {
      fontSize: '12px',
      fontFamily: 'Inter, system-ui, sans-serif'
    },
    y: {
      formatter: (value) => {
        return value ? value.toLocaleString() + ' tickets' : '0 tickets';
      }
    },
    marker: {
      show: true
    }
  },
  legend: {
    show: false
  }
}));
</script>