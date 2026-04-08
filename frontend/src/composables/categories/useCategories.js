import { ref, computed } from "vue";
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";
import { useCatForm } from '@/composables/categories/useCatForm';
import swal from "sweetalert";
export function useCategories() {
  // ดึงค่า Base URL และ Headers (Token) สำหรับยิง API
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();

  const { closeCatModal } = useCatForm();
  // --- State: ตัวแปรเก็บข้อมูลหลัก ---
  const categories = ref([]); // เก็บรายการหมวดหมู่ที่ได้จาก API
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

  // --- Methods: ฟังก์ชันการทำงาน ---

  // ฟังก์ชันดึงข้อมูล Categories จาก API
  const fetcCats = async () => {
    isLoading.value = true; // เริ่มหมุน Spinner
    try {
      // เตรียม parameters สำหรับส่งไป API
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

      // ยิง Request GET ไปยัง API
      const response = await axios.get(`${apiUrl}/admin/categories?${query}`, {
        headers,
      });
      // console.log(response); // log ดูผลลัพธ์ (เอาออกได้เมื่อขึ้น production)

      const responseData = response.data.response;

      // อัปเดตข้อมูลกลับเข้าสู่ State
      categories.value = responseData.categories || [];

      // อัปเดตข้อมูล Pagination จากที่ API ส่งกลับมา
      pagination.value.totalRecords = responseData.totalRecords || 0;
      pagination.value.totalPages = responseData.totalPages || 1;
      pagination.value.currentPage = responseData.currentPage || 1;
      pagination.value.limit = responseData.limit || 10;
    } catch (error) {
      console.error("Error fetching cat:", error);
    } finally {
      isLoading.value = false; // หยุดหมุน Spinner ไม่ว่าจะสำเร็จหรือล้มเหลว
    }
  };

  // ฟังก์ชันรีเซ็ตกลับไปหน้า 1 แล้วดึงข้อมูลใหม่ (ใช้เวลาเปลี่ยน Filter หรือ Sort)
  const resetPageAndFetch = () => {
    pagination.value.currentPage = 1;
    fetcCats();
  };

  // ฟังก์ชันเปลี่ยนหน้า (เมื่อผู้ใช้กดปุ่มเลขหน้า)
  const changePage = (page) => {
    if (page >= 1 && page <= pagination.value.totalPages) {
      pagination.value.currentPage = page;
      fetcCats();
    }
  };

  const saveCats = async(catData,closeCatModal) => {
    const { ID,name,description} = catData;
    if(!name || name.trim() === "") return swal("กรุณากรอกชื่อหมวดหมู่", { icon: "warning" });
    if(ID){ 
        const confirm = await swal({
            title: "ยืนยันการแก้ไขข้อมูล?",
            text: `คุณกำลังจะแก้ไขหมวดหมู่ "${name}"`,    
            icon: "warning",
            buttons: ["ยกเลิก", "ยืนยันการแก้ไข"],
            dangerMode: true,
          });
          if (!confirm) return;
    }

    try{
        const  method = ID ? 'put' : 'post';
        const url = ID ? `${apiUrl}/admin/categories/${ID}` : `${apiUrl}/admin/categories`;
        await axios[method](url, {Name: name,Description:description }, { headers });
        const successMsg = ID ? "แก้ไขหมวดหมู่สำเร็จ" : "เพิ่มหมวดหมู่สำเร็จ";
        swal(successMsg, { icon: "success" });
        // dela
        closeCatModal();
         fetcCats();
    }catch(error){
        console.error("Error saving cat:", error);
        return swal(`เกิดข้อผิดพลาดในการบันทึกข้อมูล: ${error}`, { icon: "error" });
    }
  }

  const deleteCats = async (catId, catName) => {
    const confirm = await swal({
      title: "ยืนยันการลบข้อมูล?",
      text: `คุณกำลังจะลบหมวดหมู่ "${catName}" ซึ่งไม่สามารถเรียกคืนได้`,
      icon: "warning",
      buttons: ["ยกเลิก", "ยืนยันการลบ"],
      dangerMode: true,
    });
    if (!confirm) return;
      try {
        await axios.delete(`${apiUrl}/admin/categories/${catId}`, { headers });
        swal("ลบหมวดหมู่สำเร็จ", { icon: "success" });
        fetcCats();
      } catch (error) {
        console.error("Error deleting cat:", error);
        alert("ไม่สามารถลบหมวดหมู่ได้", { icon: "error" });
      }
  };

  // ส่งตัวแปรและฟังก์ชันออกไปให้ Component อื่นเรียกใช้
  return {
    isLoading,
    categories,
    pagination,
    totalPagesArray,
    fetcCats,
    resetPageAndFetch,
    changePage,
    saveCats,
    deleteCats,
  };
}
