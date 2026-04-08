<template>
  <div class="h-full w-full">
    <apexchart
      type="area"
      :height="height || 300"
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
  height: {
    type: Number,
    default: 300
  }
});

const series = computed(() => [{
  name: 'จำนวนตั๋ว',
  data: props.data?.datasets?.[0]?.data || []
}]);

const chartOptions = computed(() => ({
  chart: {
    type: 'area',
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
      },
      export: {
        csv: {
          filename: 'ticket-data',
          headerCategory: 'วันที่',
          headerValue: 'จำนวน'
        },
        svg: {
          filename: 'ticket-chart'
        },
        png: {
          filename: 'ticket-chart'
        }
      }
    },
    zoom: { 
      enabled: false 
    },
    fontFamily: 'inherit',
    animations: {
      enabled: true,
      easing: 'easeinout',
      speed: 800,
      animateGradually: {
        enabled: true,
        delay: 150
      },
      dynamicAnimation: {
        enabled: true,
        speed: 350
      }
    },
    dropShadow: {
      enabled: true,
      top: 3,
      left: 0,
      blur: 4,
      opacity: 0.1
    }
  },
  dataLabels: { 
    enabled: false 
  },
  stroke: { 
    curve: 'smooth', 
    width: 3,
    lineCap: 'round'
  },
  colors: ['#6366f1'],
  fill: {
    type: 'gradient',
    gradient: { 
      shadeIntensity: 1, 
      opacityFrom: 0.5, 
      opacityTo: 0.05, 
      stops: [0, 90, 100] 
    }
  },
  markers: {
    size: 0,
    colors: ['#6366f1'],
    strokeColors: '#fff',
    strokeWidth: 2,
    hover: {
      size: 7,
      sizeOffset: 3
    }
  },
  grid: {
    show: true,
    borderColor: '#f1f5f9',
    strokeDashArray: 3,
    position: 'back',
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
      right: 10,
      bottom: 0,
      left: 10
    }
  },
  xaxis: {
    categories: props.data?.labels || [],
    axisBorder: { 
      show: false 
    },
    axisTicks: { 
      show: false 
    },
    labels: {
      style: {
        colors: '#64748b',
        fontSize: '12px',
        fontFamily: 'inherit',
        fontWeight: 500
      },
      rotate: -45,
      rotateAlways: false,
      trim: false,
      hideOverlappingLabels: true
    },
    crosshairs: {
      show: true,
      width: 1,
      position: 'back',
      opacity: 0.5,
      stroke: {
        color: '#6366f1',
        width: 1,
        dashArray: 3
      }
    },
    tooltip: {
      enabled: false
    }
  },
  yaxis: {
    min: 0,
    forceNiceScale: true,
    labels: { 
      formatter: (val) => Math.floor(val),
      style: {
        colors: '#64748b',
        fontSize: '12px',
        fontFamily: 'inherit',
        fontWeight: 500
      }
    },
    title: {
      text: 'จำนวนตั๋ว',
      style: {
        color: '#64748b',
        fontSize: '12px',
        fontFamily: 'inherit',
        fontWeight: 600
      }
    }
  },
  tooltip: { 
    enabled: true,
    shared: true,
    intersect: false,
    theme: 'light',
    style: {
      fontSize: '13px',
      fontFamily: 'inherit'
    },
    x: { 
      show: true,
      format: 'dd MMM yyyy',
      formatter: undefined
    },
    y: {
      formatter: function(val) {
        return val + ' ตั๋ว';
      },
      title: {
        formatter: (seriesName) => seriesName + ':'
      }
    },
    marker: {
      show: true
    },
    fixed: {
      enabled: false,
      position: 'topRight',
      offsetX: 0,
      offsetY: 0
    }
  },
  legend: {
    show: false
  },
  states: {
    normal: {
      filter: {
        type: 'none',
        value: 0
      }
    },
    hover: {
      filter: {
        type: 'lighten',
        value: 0.1
      }
    },
    active: {
      allowMultipleDataPointsSelection: false,
      filter: {
        type: 'darken',
        value: 0.5
      }
    }
  },
  responsive: [
    {
      breakpoint: 768,
      options: {
        chart: {
          height: 250
        },
        xaxis: {
          labels: {
            rotate: -45,
            style: {
              fontSize: '10px'
            }
          }
        },
        yaxis: {
          labels: {
            style: {
              fontSize: '10px'
            }
          },
          title: {
            style: {
              fontSize: '10px'
            }
          }
        }
      }
    },
    {
      breakpoint: 480,
      options: {
        chart: {
          height: 220
        },
        xaxis: {
          labels: {
            show: true,
            maxHeight: 60,
            style: {
              fontSize: '9px'
            }
          }
        }
      }
    }
  ]
}));
</script>

<style scoped>
/* Custom styling for ApexCharts */
:deep(.apexcharts-tooltip) {
  border-radius: 0.5rem;
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
  border: 1px solid #e2e8f0;
}

:deep(.apexcharts-tooltip-title) {
  background: #f8fafc;
  border-bottom: 1px solid #e2e8f0;
  font-weight: 600;
  padding: 8px 12px;
}

:deep(.apexcharts-tooltip-series-group) {
  padding: 6px 12px;
}

:deep(.apexcharts-xaxistooltip) {
  display: none;
}

:deep(.apexcharts-toolbar) {
  z-index: 10;
}

/* Smooth hover transition */
:deep(.apexcharts-area) {
  transition: all 0.3s ease;
}

/* Custom scrollbar for responsive */
:deep(.apexcharts-canvas) {
  scrollbar-width: thin;
  scrollbar-color: #cbd5e1 #f1f5f9;
}

:deep(.apexcharts-canvas)::-webkit-scrollbar {
  height: 6px;
}

:deep(.apexcharts-canvas)::-webkit-scrollbar-track {
  background: #f1f5f9;
  border-radius: 3px;
}

:deep(.apexcharts-canvas)::-webkit-scrollbar-thumb {
  background: #cbd5e1;
  border-radius: 3px;
}

:deep(.apexcharts-canvas)::-webkit-scrollbar-thumb:hover {
  background: #94a3b8;
}
</style>