import { ref, computed } from "vue";
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";
import swal from "sweetalert";

export function GetReportYear() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();

  const isloading = ref(false);
  const reportData = ref([]); // เก็บข้อมูลรายเดือน 12 เดือน
  const summaryData = ref(null); // สำหรับเก็บ yearly_summary

  const currentDate = new Date();
  const currentYear = ref(currentDate.getFullYear());

  const filters = ref({
    Year: currentYear.value,
  });

  // สร้างตัวเลือกปี (ย้อนหลัง 5 ปี)
  const yearOptions = [];
  const thisYear = new Date().getFullYear();
  for (let i = 0; i < 5; i++) {
    yearOptions.push(thisYear - i);
  }

  const fetchReportYear = async () => {
    isloading.value = true;
    try {
      // ตัวอย่างการเรียก API จริง (ปรับ Endpoint ตาม Backend ของคุณ)
      const res = await axios.get(`${apiUrl}/admin/report/year`, {
        params: { year: filters.value.Year},
        headers
      });
      if (res.data && res.data.response) {
        reportData.value = res.data.response.monthly_data;
        summaryData.value = res.data.response.yearly_summary;
      }
    } catch (error) {
      console.error("Fetch Error:", error);
      swal("ผิดพลาด", "ไม่สามารถโหลดข้อมูลได้", "error");
    } finally {
      isloading.value = false;
    }
  };

  return {
    isloading,
    filters,
    reportData,
    yearOptions,
    fetchReportYear
  };
}