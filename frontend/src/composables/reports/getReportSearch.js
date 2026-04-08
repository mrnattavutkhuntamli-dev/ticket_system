import { ref, computed } from "vue"; // เพิ่ม computed
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";
import swal from "sweetalert";

export function GetReportSearch() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();

  const isloading = ref(false);
  const searchResult = ref([]);

  // ตั้งค่าเริ่มต้นเป็นวันที่ 1 ของเดือนนี้ ถึง วันปัจจุบัน
  const now = new Date();
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1).toISOString().split("T")[0];
  const today = now.toISOString().split("T")[0];

  const filters = ref({
    startDate: firstDay,
    endDate: today,
  });

  // --- Pagination State ---
  const pagination = ref({
    currentPage: 1,
    limit: 100,
    totalRecords: 0,
    totalPages: 1,
  });

  // --- Computed: คำนวณเลขหน้าเพื่อแสดงใน UI ---
  const totalPagesArray = computed(() => {
    const pages = [];
    const maxPagesToShow = 5;
    const total = pagination.value.totalPages;
    const current = pagination.value.currentPage;
    
    let startPage, endPage;
    if (total <= maxPagesToShow) {
      startPage = 1;
      endPage = total;
    } else {
      if (current <= 3) {
        startPage = 1;
        endPage = 5;
      } else if (current + 2 >= total) {
        startPage = total - 4;
        endPage = total;
      } else {
        startPage = current - 2;
        endPage = current + 2;
      }
    }
    for (let i = startPage; i <= endPage; i++) {
      if(i > 0) pages.push(i);
    }
    return pages;
  });

  const fetchSearch = async (page = 1) => {
    isloading.value = true;
    try {
      const res = await axios.get(`${apiUrl}/admin/report/date_range`, {
        params: {
          start: filters.value.startDate,
          end: filters.value.endDate,
          page: page, // ส่งหน้าไปยัง Go
          limit: pagination.value.limit, // ส่ง limit
        },
        headers,
      });
      // แมปข้อมูลให้ตรงกับ JSON โครงสร้าง { response: { tickets: [], pagination: {} } }
      if (res.data.response) {
        const responseData = res.data.response;
        searchResult.value = responseData.tickets || [];
        pagination.value.totalRecords = responseData.pagination.total_records; // อัพเดทจำนวนข้อมูลทั้งหมด
        pagination.value.totalPages = responseData.pagination.total_pages; // อัพเดทจำนวนหน้าทั้งหมด
        pagination.value.currentPage = responseData.pagination.current_page; // อัพเดทหน้าปัจจุบัน
        pagination.value.limit = responseData.pagination.limit; // อัพเดทจำนวนรายการต่อหน้า
      }
    } catch (error) {
      console.error("Search Error:", error);
      // ดึง Message จาก Go (เช่น "ค้นหาได้ไม่เกิน 3 เดือน") มาแสดง
      const errorMsg = error.response?.data?.error || "ไม่สามารถดึงข้อมูลได้";
      console.log(errorMsg)
    } finally {
      isloading.value = false;
    }
  };

  const exportExcel = async () => {
    try {
      isloading.value = true;
      const res = await axios.get(`${apiUrl}/admin/report/date_range/export`, { // ปรับ path ตามจริง
        params: { start: filters.value.startDate, end: filters.value.endDate },
        headers,
        responseType: "blob",
      });

      const url = window.URL.createObjectURL(new Blob([res.data]));
      const link = document.createElement("a");
      link.href = url;
      link.setAttribute("download", `report-${filters.value.startDate}-to-${filters.value.endDate}.xlsx`);
      document.body.appendChild(link);
      link.click();
      link.remove();
    } catch (error) {
      swal("Export Failed", "ไม่สามารถส่งออกไฟล์ได้", "error");
    } finally {
        isloading.value = false;
    }
  };
  const resetPageAndFetch = () => {
    pagination.value.currentPage = 1;
    fetchSearch();
  };
const changePage = (page) => {
    if (page >= 1 && page <= pagination.value.totalPages) {
        pagination.value.currentPage = page;
        fetchSearch(page); // <-- ต้องส่งเลขหน้าเข้าไปให้ axios ด้วยครับ
    }
};
  return {
    isloading,
    filters,
    searchResult,
    pagination,      // ส่งออกไปให้ UI
    totalPagesArray, // ส่งออกไปให้ UI
    fetchSearch,
    exportExcel,
    resetPageAndFetch,
    changePage,
  };
}