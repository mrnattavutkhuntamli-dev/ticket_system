import { ref, computed } from "vue";
import axios from "axios";
import swal from "sweetalert";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";

export function useTicketOffice() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();

  const tickets = ref([]);
  const ticketCats = ref([]);
  const ticketPriorities = ref([]);
  const officers = ref([]);

  const isLoading = ref(false);

  const filters = ref({
    search: "",
    status: "",
    limit: 100,
  });

  const pagination = ref({
    currentPage: 1,
    limit: 100,
    totalRecords: 0,
    totalPages: 1,
  });

  let searchTimeout = null;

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
      if (current <= 2) {
        startPage = 1;
        endPage = maxPagesToShow;
      } else if (current + 2 >= total) {
        startPage = total - maxPagesToShow + 1;
        endPage = total;
      } else {
        startPage = current - 2;
        endPage = current + 2;
      }
    }

    for (let i = startPage; i <= endPage; i++) {
      pages.push(i);
    }
    return pages;
  });

  const fetchOfficer = async () => {
    const results = await axios.get(`${apiUrl}/protected/officer`, { headers });
    // console.log(results);
    const data = results.data.response;
    officers.value = data;
  };

  const fetchcategories = async () => {
    const results = await axios.get(`${apiUrl}/protected/categories`, {
      headers,
    });
    const data =
      results.data.response?.categories ||
      results.data.categories ||
      results.data;
    ticketCats.value = Array.isArray(data) ? data : [];
  };

  const fetchTicketPriorities = async () => {
    const results = await axios.get(`${apiUrl}/protected/priorities`, {
      headers,
    });
    const data =
      results.data.response?.priorities ||
      results.data.priorities ||
      results.data;
    ticketPriorities.value = Array.isArray(data) ? data : [];
  };

  const fetchTickets = async () => {
    isLoading.value = true; // เริ่มโหลดข้อมูล
    try {
      const params = {
        ...filters.value,
        page: pagination.value.currentPage,
        limit: filters.value.limit,
      };
      // console.log(params)
      // ลบพารามิเตอร์ที่มีค่าว่าง
      Object.keys(params).forEach(
        (key) => params[key] === "" && delete params[key],
      );

      const query = new URLSearchParams(params).toString();
      const results = await axios.get(
        `${apiUrl}/officer/tickets/assigned_to?${query}`,
        {
          headers,
        },
      );
    //   console.log(results);
      const data = results.data.response;
      tickets.value = data.tickets || [];

      // อัพเดตข้อมูล pagination
      pagination.value.totalRecords = data.total_records;
      pagination.value.totalPages = data.total_pages;
      pagination.value.currentPage = data.current_page;
      pagination.value.limit = data.limit;
    } catch (error) {
      console.error("Error fetching tickets:", error);
      isLoading.value = false; // โหลดข้อมูลเสร็จสิ้น
    } finally {
      isLoading.value = false; // โหลดข้อมูลเสร็จสิ้น
    }
  };
  const changePage = (page) => {
    if (page >= 1 && page <= pagination.value.totalPages) {
      pagination.value.currentPage = page;
      fetchTickets();
    }
  };
  const clearSearchTimeout = () => {
    if (searchTimeout) {
      clearTimeout(searchTimeout);
      searchTimeout = null;
    }
  };

  const resetPageAndFetch = () => {
    pagination.value.currentPage = 1;
    fetchTickets();
  };

  const handleSaveTicket = async (payload, closeTicketModal) => {
    try {
      if (payload.ID) {
        await axios.put(`${apiUrl}/officer/tickets/${payload.ID}`, payload, {
          headers,
        });
      }
      const successMsg = payload.ID ? "แก้ไขข้อมูลสำเร็จ" : "เพิ่มข้อมูลสำเร็จ";
      swal(successMsg, { icon: "success" });
      await fetchTickets();
      closeTicketModal();
    } catch (error) {
      console.error("Error saving ticket:", error);
    }
  };

  const handleDeleteTicket = async (ticketId, ticketName) => {
    const confirm = await swal({
      title: `คุณแน่ใจหรือไม่ที่ต้องกาารลบข้อมูล ${ticketName}`,
      text: "การลบใบแจ้งซ่อมนี้จะไม่สามารถกู้คืนได้",
      icon: "warning",
      buttons: ["ยกเลิก", "ยืนยันการลบ"],
      dangerMode: true,
    });
    if (!confirm) return null;

    try {
      await axios.delete(`${apiUrl}/user/tickets/${ticketId}`, { headers });
      swal(`ลบข้อมูลสำเร็จ`, { icon: "success" });
      fetchTickets();
    } catch (error) {
      console.log(`Error delete ticket: ${error}`);
      swal("ไม่สามารถลบข้อมูลนี้ได้", { icon: "error" });
    }
  };

  return {
    isLoading,
    tickets,
    filters,
    pagination,
    changePage,
    totalPagesArray,
    resetPageAndFetch,
    fetchTickets,
    ticketCats,
    fetchcategories,
    ticketPriorities,
    fetchTicketPriorities,
    officers,
    fetchOfficer,
    handleSaveTicket,
    handleDeleteTicket,
  };
}
