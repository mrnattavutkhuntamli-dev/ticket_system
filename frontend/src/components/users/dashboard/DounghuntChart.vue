<template>
  <div class="h-full w-full flex items-center justify-center relative">
    <apexchart
      type="donut"
      :width="width || 280"
      :height="height || 280"
      :options="chartOptions"
      :series="series"
    ></apexchart>
  </div>
</template>

<script setup>
import { computed  , defineAsyncComponent} from 'vue';
const apexchart = defineAsyncComponent(() => import('vue3-apexcharts'));

const props = defineProps({
  data: {
    type: Object,
    default: () => ({})
  },
  width: {
    type: Number,
    default: 280
  },
  height: {
    type: Number,
    default: 280
  }
});

const series = computed(() => props.data?.datasets?.[0]?.data || []);

const chartOptions = computed(() => ({
  labels: props.data?.labels || [],
  colors: [
    '#6366f1', // Indigo
    '#8b5cf6', // Purple
    '#ec4899', // Pink
    '#f59e0b', // Amber
    '#10b981', // Emerald
    '#3b82f6', // Blue
  ],
  legend: { 
    show: false 
  },
  dataLabels: { 
    enabled: true,
    formatter: function(val) {
      return val.toFixed(0) + '%';
    },
    style: {
      fontSize: '12px',
      fontFamily: 'inherit',
      fontWeight: 600,
      colors: ['#ffffff']
    },
    background: {
      enabled: false
    },
    dropShadow: {
      enabled: true,
      top: 1,
      left: 1,
      blur: 1,
      opacity: 0.5
    }
  },
  plotOptions: {
    pie: {
      donut: {
        size: '70%',
        background: 'transparent',
        labels: {
          show: true,
          name: {
            show: true,
            fontSize: '14px',
            fontFamily: 'inherit',
            fontWeight: 500,
            color: '#64748b',
            offsetY: -10,
            formatter: function(val) {
              return val;
            }
          },
          value: {
            show: true,
            fontSize: '28px',
            fontFamily: 'inherit',
            fontWeight: 700,
            color: '#1e293b',
            offsetY: 10,
            formatter: function(val) {
              return val;
            }
          },
          total: {
            show: true,
            showAlways: true,
            label: 'ทั้งหมด',
            fontSize: '14px',
            fontFamily: 'inherit',
            fontWeight: 500,
            color: '#64748b',
            formatter: function(w) {
              const total = w.globals.seriesTotals.reduce((a, b) => a + b, 0);
              return total;
            }
          }
        }
      }
    }
  },
  stroke: { 
    show: true,
    width: 2,
    colors: ['#ffffff']
  },
  states: {
    hover: {
      filter: {
        type: 'lighten',
        value: 0.15
      }
    },
    active: {
      filter: {
        type: 'darken',
        value: 0.15
      }
    }
  },
  tooltip: {
    enabled: true,
    theme: 'light',
    style: {
      fontSize: '13px',
      fontFamily: 'inherit'
    },
    y: {
      formatter: function(val, { seriesIndex, w }) {
        const total = w.globals.seriesTotals.reduce((a, b) => a + b, 0);
        const percentage = ((val / total) * 100).toFixed(1);
        return `${val} (${percentage}%)`;
      }
    },
    fillSeriesColor: false,
    marker: {
      show: true
    }
  },
  responsive: [
    {
      breakpoint: 480,
      options: {
        chart: {
          width: 240
        },
        plotOptions: {
          pie: {
            donut: {
              labels: {
                value: {
                  fontSize: '24px'
                },
                total: {
                  fontSize: '12px'
                }
              }
            }
          }
        }
      }
    }
  ]
}));
</script>

<style scoped>
/* Custom styling for ApexCharts if needed */
:deep(.apexcharts-canvas) {
  margin: 0 auto;
}

:deep(.apexcharts-legend) {
  padding: 0 !important;
}
</style>