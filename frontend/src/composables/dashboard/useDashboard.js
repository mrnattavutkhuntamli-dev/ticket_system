import { ref, computed } from "vue";
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";

export function useDashboard() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();
  const dashboardData = ref(null);
  const loading = ref(false);

  const fetchDashboard = async (year = "2026") => {
    loading.value = true;
    try {
      const response = await axios.get(`${apiUrl}/admin/report/getDashboard`, {
        params: { year },
        headers,
      });
      dashboardData.value = response.data.response;
    } catch (err) {
      console.error("API Error:", err);
    } finally {
      loading.value = false;
    }
  };

  // รวมข้อมูลสำหรับ ApexCharts ไว้ในที่เดียว
  const charts = computed(() => {
    const data = dashboardData.value;
    return {
      category: {
        series: data?.category_stats?.map(i => i.count) || [],
        labels: data?.category_stats?.map(i => i.name) || []
      },
      department: {
        series: [{ name: 'Tickets', data: data?.department_stats?.map(i => i.count) || [] }],
        labels: data?.department_stats?.map(i => i.name) || []
      },
      trend: {
        series: [{ name: 'Volume', data: data?.daily_trend?.map(i => i.count) || [] }],
        labels: data?.daily_trend?.map(i => i.date) || []
      }
    };
  });

  return { dashboardData, loading, fetchDashboard, charts };
}