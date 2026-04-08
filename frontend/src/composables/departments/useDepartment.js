import { ref, computed } from "vue";
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";

export function useDepartment() {
  // ดึงค่า Base URL และ Headers (Token) สำหรับยิง API
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();

  // --- State: ตัวแปรเก็บข้อมูลหลัก ---
  const departments = ref([]); // เก็บรายการแผนกที่ได้จาก API
  const isLoading = ref(false); // เก็บสถานะการโหลด (true=กำลังโหลด, false=เสร็จแล้ว)
  // --- Pagination: ตัวแปรจัดการเกี่ยวกับการแบ่งหน้า ---
  const pagination = ref({
    currentPage: 1, // หน้าปัจจุบัน
    limit: 10, // จำนวนรายการต่อหน้า
    totalRecords: 0, // จำนวนข้อมูลทั้งหมด
    totalPages: 1, // จำนวนหน้าทั้งหมด
  });
  // --- Computed: การคำนวณเลขหน้า ---
  // ใช้คำนวณว่าจะแสดงปุ่มเลขหน้าอะไรบ้าง (เช่น [1, 2, 3, 4, 5])
  const totalPagesArray = computed(() => {
    const pages = [];
    const maxPagesToShow = 5; // กำหนดให้แสดงเลขหน้าสูงสุดแค่ 5 ปุ่ม
    const total = pagination.value.totalPages;
    const current = pagination.value.currentPage;
    let startPage, endPage;
    // Logic การหาหน้าเริ่มต้นและหน้าสิ้นสุด
    if (total <= maxPagesToShow) {
      // ถ้าจำนวนหน้าทั้งหมด น้อยกว่า 5 -> แสดงทั้งหมดเลย
      startPage = 1;
      endPage = total;
    } else {
      // ถ้าหน้าเยอะกว่า 5 -> ต้องคำนวณให้หน้าปัจจุบันอยู่ตรงกลาง
      if (current <= 2) {
        // อยู่หน้าแรกๆ -> แสดง 1 ถึง 5
        startPage = 1;
        endPage = maxPagesToShow;
      } else if (current + 2 >= total) {
        // อยู่หน้าท้ายๆ -> แสดง 5 หน้าสุดท้าย
        startPage = total - maxPagesToShow + 1;
        endPage = total;
      } else {
        // อยู่ตรงกลาง -> แสดง หน้าปัจจุบัน +/- 2 หน้า
        startPage = current - 2;
        endPage = current + 2;
      }
    }
    // วนลูปสร้าง Array เลขหน้า
    for (let i = startPage; i <= endPage; i++) {
      pages.push(i);
    }
    return pages;
  });

  // Method ต่างๆ (เช่น fetchDepartments) สามารถเพิ่มได้ที่นี่
  const fetchDepartments = async () => {
    isLoading.value = true;
    try {
      const params = {
        page: pagination.value.currentPage,
        limit: pagination.value.limit,
      };

      // ลบ parameters ที่เป็นค่าว่างทิ้ง (Clean params)
      Object.keys(params).forEach(
        (key) => params[key] === "" && delete params[key]
      );

      // แปลง object params เป็น query string (เช่น page=1&limit=10)
      const query = new URLSearchParams(params).toString();
      const response = await axios.get(`${apiUrl}/admin/departments?${query}`, {
        headers,
      });
      // ดึงข้อมูลจาก response

      const responseData = response.data.response;

      departments.value = responseData.departments; // อัพเดทรายการแผนก
      pagination.value.totalRecords = responseData.totalRecords; // อัพเดทจำนวนข้อมูลทั้งหมด
      pagination.value.totalPages = responseData.totalPages; // อัพเดทจำนวนหน้าทั้งหมด
      pagination.value.currentPage = responseData.currentPage; // อัพเดทหน้าปัจจุบัน
      pagination.value.limit = responseData.limit; // อัพเดทจำนวนรายการต่อหน้า
    } catch (error) {
      console.log(error);
      console.error("Error fetching departments:", error);
    } finally {
      isLoading.value = false; // หยุดหมุน Spinner
    }
  };

  // ฟังก์ชันรีเซ็ตกลับไปหน้า 1 แล้วดึงข้อมูลใหม่ (ใช้เวลาเปลี่ยน Filter หรือ Sort)
  const resetPageAndFetch = () => {
    pagination.value.currentPage = 1;
    fetchDepartments();
  };
  // ฟังก์ชันเปลี่ยนหน้า (เมื่อผู้ใช้กดปุ่มเลขหน้า)
  const changePage = (page) => {
    if (page >= 1 && page <= pagination.value.totalPages) {
      pagination.value.currentPage = page;
      fetchDepartments();
    }
  };

  const HandleSave = async (DeptDat, closeDepModal) => {
    const { ID, name, description } = DeptDat; // ดึงค่าจาก formData
    if (!name || name.trim() === '')  return swal("กรุณากรอกข้อมูล", "กรุณาใส่ชื่อแผนกให้ถูกต้อง", { icon: "warning" });
    if (ID) {
        const confirmEdit = await swal({
            title: "ยืนยันการแก้ไข?",
            text: `คุณแน่ใจที่จะบันทึกการแก้ไขแผนก "${name}" หรือไม่!`,
            icon: "warning",
            buttons: ["ยกเลิก", "ยืนยัน"],
            dangerMode: true,
        });
        if (!confirmEdit) return; // ยกเลิกถ้าไม่ยืนยัน
    }
    try{
        const method = ID ? 'put' : 'post'; // กำหนดวิธีการตามว่ามี ID หรือไม่
        const url = ID ? `${apiUrl}/admin/departments/${ID}` : `${apiUrl}/admin/departments`; // กำหนด URL ตามว่ามี ID หรือไม่
        await axios[method](url, { Name: name, Description: description }, { headers }); // ส่งคำขอไปยัง API
        const successMessage = ID ? 'แก้ไขแผนกสำเร็จ' : 'สร้างแผนกสำเร็จ'; // กำหนดข้อความสำเร็จตามว่ามี ID หรือไม่
        swal(successMessage, { icon: "success" });
        closeDepModal()
        fetchDepartments(); // โหลดข้อมูลใหม่
    }catch(error){
        console.log(`SAVE Department Error: ${error}`)
        return swal(`เกิดข้อผิดพลาดในการบันทึกข้อมูล: ${error}`, { icon: "error" });
    }
  }

  const DeleteDep = async (depId, depName) => {
    const confirmDelete = await swal({
      title: "ยืนยันการลบข้อมูล?",
      text: `คุณกำลังจะลบแผนก "${depName}" ซึ่งไม่สามารถเรียกคืนได้`,
      icon: "warning",
      buttons: ["ยกเลิก", "ยืนยันการลบ"],
      dangerMode: true,
    });
    if (!confirmDelete) return;
    try {
      await axios.delete(`${apiUrl}/admin/departments/${depId}`, { headers });
      swal("ลบแผนกสำเร็จ", { icon: "success" });
      resetPageAndFetch();
    } catch (error) {
      swal(`ลบแผนกไม่สำเร็จ: ${error}`, { icon: "error" });
    }
  };

  return {
    departments,
    fetchDepartments,
    isLoading,
    pagination,
    totalPagesArray,
    resetPageAndFetch,
    changePage,
    HandleSave,
    DeleteDep,
  };
}
