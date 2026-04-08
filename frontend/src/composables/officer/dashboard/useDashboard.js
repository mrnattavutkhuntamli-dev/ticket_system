import { ref, computed } from 'vue'
import axios from 'axios'
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";

export function useDashboard() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();
  const analytics = ref(null)
  const loading = ref(false)
  const error = ref(null)

  const fetchAnalytics = async (year = '') => {
    loading.value = true
    error.value = null
    try {
      
      // ยิงไปที่ Endpoint (userID ถูกดึงจาก Token ในฝั่ง Go)
      const res = await axios.get(`${apiUrl}/officer/dashboard`, {
        headers: headers // ใช้ headers จาก getAuthHeaders
      });

      analytics.value = res.data.response;
    } catch (err) {
      console.error("Dashboard Error:", err);
      error.value = err.response?.data?.message || 'Failed to load dashboard data';
    } finally {
      loading.value = false
    }
  }

  // เตรียม Data สำหรับ Line Chart (Daily Trend)
  const lineChartData = computed(() => {
    if (!analytics.value || !analytics.value.daily_trend) return null
    return {
      labels: analytics.value.daily_trend.map(d => d.date),
      datasets: [{
        label: 'Daily Tickets',
        data: analytics.value.daily_trend.map(d => d.count),
        borderColor: '#6366f1',
        backgroundColor: 'rgba(99, 102, 241, 0.2)',
        tension: 0.4,
        fill: true
      }]
    }
  })

  // เตรียม Data สำหรับ Doughnut Chart (Category Stats)
  const doughnutData = computed(() => {
    if (!analytics.value || !analytics.value.category_stats) return null
    return {
      labels: analytics.value.category_stats.map(c => c.name),
      datasets: [{
        data: analytics.value.category_stats.map(c => c.count),
        backgroundColor: ['#6366f1', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6'],
        borderWidth: 0
      }]
    }
  })

  return { analytics, loading, error, fetchAnalytics, lineChartData, doughnutData }
}