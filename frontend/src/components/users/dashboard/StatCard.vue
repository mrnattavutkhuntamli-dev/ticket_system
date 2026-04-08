<template>
  <div class="bg-white p-6 rounded-2xl shadow-md hover:shadow-xl transition-all duration-300 border border-slate-200 hover:border-slate-300 flex flex-col justify-between relative overflow-hidden group">
    <!-- Background Decoration -->
    <div class="absolute top-0 right-0 w-24 h-24 opacity-5 transform translate-x-8 -translate-y-8 transition-transform group-hover:scale-110" :class="bgColor">
      <div class="w-full h-full rounded-full"></div>
    </div>
    
    <!-- Icon Badge -->
    <div v-if="icon" class="flex items-center justify-between mb-3">
      <div class="w-12 h-12 rounded-xl flex items-center justify-center text-xl transition-transform group-hover:scale-110" :class="bgColor">
        <span :class="color">{{ icon }}</span>
      </div>
      <div v-if="trend" class="flex items-center gap-1 text-xs font-medium" :class="trendColor">
        <svg v-if="trend > 0" class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M5.293 9.707a1 1 0 010-1.414l4-4a1 1 0 011.414 0l4 4a1 1 0 01-1.414 1.414L11 7.414V15a1 1 0 11-2 0V7.414L6.707 9.707a1 1 0 01-1.414 0z" clip-rule="evenodd"/>
        </svg>
        <svg v-else-if="trend < 0" class="w-3 h-3" fill="currentColor" viewBox="0 0 20 20">
          <path fill-rule="evenodd" d="M14.707 10.293a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0l-4-4a1 1 0 111.414-1.414L9 12.586V5a1 1 0 012 0v7.586l2.293-2.293a1 1 0 011.414 0z" clip-rule="evenodd"/>
        </svg>
        <span>{{ Math.abs(trend) }}%</span>
      </div>
    </div>

    <!-- Title -->
    <div class="text-slate-600 text-sm font-medium mb-3 flex items-center gap-2">
      {{ title }}
      <div v-if="tooltip" class="group/tooltip relative">
        <svg class="w-4 h-4 text-slate-400 hover:text-slate-600 cursor-help" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/>
        </svg>
        <div class="invisible group-hover/tooltip:visible absolute bottom-full left-1/2 transform -translate-x-1/2 mb-2 px-3 py-2 bg-slate-800 text-white text-xs rounded-lg whitespace-nowrap z-10">
          {{ tooltip }}
          <div class="absolute top-full left-1/2 transform -translate-x-1/2 border-4 border-transparent border-t-slate-800"></div>
        </div>
      </div>
    </div>

    <!-- Value -->
    <div class="flex items-baseline gap-2">
      <span class="text-3xl font-bold tracking-tight transition-colors" :class="color">
        {{ formattedValue }}
      </span>
      <span v-if="unit" class="text-slate-400 text-sm font-normal">
        {{ unit }}
      </span>
    </div>

    <!-- Subtitle or Additional Info -->
    <div v-if="subtitle" class="text-slate-500 text-xs mt-2 flex items-center gap-1">
      <svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6"/>
      </svg>
      {{ subtitle }}
    </div>

    <!-- Progress Bar (Optional) -->
    <div v-if="progress !== undefined" class="mt-4">
      <div class="w-full bg-slate-100 rounded-full h-1.5 overflow-hidden">
        <div 
          class="h-full rounded-full transition-all duration-500 ease-out" 
          :class="progressColor || bgColor"
          :style="{ width: `${progress}%` }"
        ></div>
      </div>
      <div class="text-xs text-slate-500 mt-1 text-right">{{ progress }}%</div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
  title: {
    type: String,
    required: true
  },
  value: {
    type: [String, Number],
    required: true
  },
  unit: {
    type: String,
    default: ''
  },
  color: {
    type: String,
    default: 'text-slate-900'
  },
  bgColor: {
    type: String,
    default: 'bg-slate-100'
  },
  icon: {
    type: String,
    default: ''
  },
  trend: {
    type: Number,
    default: null
  },
  subtitle: {
    type: String,
    default: ''
  },
  tooltip: {
    type: String,
    default: ''
  },
  progress: {
    type: Number,
    default: undefined
  },
  progressColor: {
    type: String,
    default: ''
  }
});

// Format value with commas for large numbers
const formattedValue = computed(() => {
  if (typeof props.value === 'number') {
    return props.value.toLocaleString('th-TH');
  }
  return props.value;
});

// Determine trend color
const trendColor = computed(() => {
  if (props.trend > 0) return 'text-emerald-600';
  if (props.trend < 0) return 'text-rose-600';
  return 'text-slate-500';
});
</script>

<style scoped>
/* Smooth transitions */
.group:hover .group-hover\:scale-110 {
  transform: scale(1.1);
}

/* Custom tooltip animation */
@keyframes tooltipFadeIn {
  from {
    opacity: 0;
    transform: translate(-50%, -4px);
  }
  to {
    opacity: 1;
    transform: translate(-50%, 0);
  }
}

.group-hover\/tooltip:hover .invisible {
  animation: tooltipFadeIn 0.2s ease-out;
}
</style>