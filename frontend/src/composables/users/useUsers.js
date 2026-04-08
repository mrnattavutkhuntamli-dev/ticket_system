// src/composables/useUsers.js
import { ref, computed } from "vue";
import axios from "axios";
import swal from "sweetalert";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";
import dayjs from "dayjs";

export function useUsers() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();

  // State
  const users = ref([]);
  const isLoading = ref(false);

  // Filters
  const filters = ref({
    search: "",
    role: "",
    department_id: "",
    is_active:'',
    limit:10,
  });

  // Pagination
  const pagination = ref({
    currentPage: 1,
    limit: 10,
    totalRecords: 0,
    totalPages: 1,
  });

  let searchTimeout = null;

  // Computed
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

  // Methods
  const fetchUsers = async () => {
    isLoading.value = true;
    try {
      const params = {
        ...filters.value,
        page: pagination.value.currentPage,
        limit: pagination.value.limit,
      };

      Object.keys(params).forEach(
        (key) => params[key] === "" && delete params[key]
      );
      const query = new URLSearchParams(params).toString();

      const response = await axios.get(`${apiUrl}/admin/users?${query}`, {
        headers,
      });
      const responseData = response.data.response;

      users.value = responseData.users || [];

      pagination.value.totalRecords = responseData.totalRecords || 0;
      pagination.value.totalPages = responseData.totalPages || 1;
      pagination.value.currentPage = responseData.currentPage || 1;
      pagination.value.limit = responseData.limit || 10;
    } catch (error) {
      console.error("Error fetching users:", error);
    } finally {
      isLoading.value = false;
    }
  };

  const debounceSearch = () => {
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(() => {
      pagination.value.currentPage = 1;
      fetchUsers();
    }, 300);
  };

  const resetPageAndFetch = () => {
    pagination.value.currentPage = 1;
    fetchUsers();
  };

  const changePage = (page) => {
    if (page >= 1 && page <= pagination.value.totalPages) {
      pagination.value.currentPage = page;
      fetchUsers();
    }
  };
  
const handleSaveUser = async (userData, closeUserModal) => {
  const { ID, name, email, password, role, DepartmentID } = userData;

  // 1. Validation (ปรับให้สั้นลง)
  if (!name?.trim()) return swal("กรุณากรอกชื่อผู้ใช้งาน", { icon: "warning" });
  if (!email?.trim()) return swal("กรุณากรอกอีเมลผู้ใช้งาน", { icon: "warning" });
  if (!ID && !password) return swal("กรุณากรอกรหัสผ่าน", { icon: "warning" }); // เช็ค pass เฉพาะตอนสร้างใหม่
  if (!role) return swal("กรุณาเลือกบทบาท", { icon: "warning" });
  if (!DepartmentID) return swal("กรุณาเลือกแผนก", { icon: "warning" });

  // 2. Confirmation (ต้องมี await)
  if (ID) {
    const confirm = await swal({ // <--- เติม await ตรงนี้
      title: `ยืนยันการแก้ไข?`,
      text: `คุณต้องการแก้ไขข้อมูลของ: ${name}`,
      icon: "warning",
      buttons: ["ยกเลิก", "ยืนยันการแก้ไข"],
      dangerMode: true,
    });
    if (!confirm) return;
  }

  try {
    const url = `${apiUrl}/admin/users${ID ? `/${ID}` : ""}`;
    await axios[ID ? "put" : "post"](
      url,
      { Name: name, Email: email, Password: password, Role: role, DepartmentID },
      { headers }
    );

    // 3. Success UI (ใช้ await swal เพื่อให้ปิด Modal จังหวะที่กด OK)
    await swal(ID ? "แก้ไขสำเร็จ" : "เพิ่มสำเร็จ", { icon: "success" });
    
    if (closeUserModal) closeUserModal();
    fetchUsers();
  } catch (error) {
    console.error("Error saving user:", error);
    swal("เกิดข้อผิดพลาด", error.response?.data?.message || "บันทึกไม่สำเร็จ", "error");
  }
};
  const deleteUser = async (userId, userName) => {
    const confirm = await swal({
      title: `คุณแน่ใจหรือไม่ที่ต้องการลบผู้ใช้งาน: ${userName}?`,
      text: "ยืนยันการทำงาน",
      icon: "warning",
      buttons: ["ยกเลิก", "ยืนยันการลบ"],
      dangerMode: true,
    });
    if (!confirm) return;
    try {
      await axios.delete(`${apiUrl}/admin/users/${userId}`, { headers });
      swal("ลบหมวดผู้ใช้งานสำเร็จ", { icon: "success" });
      fetchUsers();
    } catch (error) {
      console.error("Error deleting user:", error);
      swal("ไม่สามารถลบผู้ใช้งานได้", { icon: "error" });
    }
  };

  const handleRestoreUser = async (userId) => {
    const confirm = await swal({
      title: `คุณแน่ใจหรือไม่ที่ต้องการกู้คืนผู้ใช้งานนี้?`,
      icon: "warning",
      buttons: ["ยกเลิก", "ยืนยันการกู้คืน"],
      dangerMode: true,
    });
    if (!confirm) return;
    try {
      const url = `${apiUrl}/admin/users/restore/${userId}`;
      await axios.patch(url, {}, { headers });
      swal("กู้คืนผู้ใช้งานสำเร็จ", { icon: "success" });
      resetPageAndFetch();
    } catch (error) {
      console.error("Error restoring user:", error);
      swal("ไม่สามารถกู้คืนผู้ใช้งานได้", { icon: "error" });
    }
  };

  // **แก้ไขไวยากรณ์: เพิ่ม const**
  const getTimeSinceCreation = (isoDateString) => {
    const startDate = dayjs(isoDateString);
    const now = dayjs();

    // 1. คำนวณผลต่างรวมเป็นหน่วย 'มิลลิวินาที'
    const diffMs = now.diff(startDate);

    if (diffMs < 0) {
      return "ยังไม่ถึงเวลา";
    }

    // 2. แปลงผลต่างกลับไปเป็น วัน ชั่วโมง นาที
    const msInSecond = 1000;
    const msInMinute = msInSecond * 60;
    const msInHour = msInMinute * 60;
    const msInDay = msInHour * 24;

    const days = Math.floor(diffMs / msInDay);
    let remainderMs = diffMs % msInDay;

    const hours = Math.floor(remainderMs / msInHour);
    remainderMs = remainderMs % msInHour;

    const minutes = Math.floor(remainderMs / msInMinute);

    // 3. สร้าง String สำหรับแสดงผล
    let result = "";
    if (days > 0) {
      result += `${days} วัน `;
    }
    if (hours > 0 || days > 0) {
      result += `${hours} ชั่วโมง `;
    }
    result += `${minutes} นาที`;

    return result.trim();
  };

  return {
    users,
    isLoading,
    filters,
    pagination,
    totalPagesArray,
    fetchUsers,
    debounceSearch,
    resetPageAndFetch,
    changePage,
    handleSaveUser,
    deleteUser,
    handleRestoreUser,
    // *** เพิ่มฟังก์ชันที่ถูกแก้ไขแล้วในส่วน return ***
    getTimeSinceCreation,
  };
}
