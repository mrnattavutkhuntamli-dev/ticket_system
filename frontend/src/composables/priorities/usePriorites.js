import { ref, computed } from 'vue';
import axios from 'axios';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';
import swal from 'sweetalert';
export function usePriorities() {
    // ดึงค่า Base URL และ Headers (Token) สำหรับยิง API
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();
    // --- State: ตัวแปรเก็บข้อมูลหลัก ---
    const priorities = ref([]); // เก็บรายการสถานะที่ได้จาก API
    const isLoading = ref(false); // เก็บสถานะการโหลด (true=กำลังโหลด, false=เสร็จแล้ว)

    const pagination = ref({
        currentPage: 1, // หน้าปัจจุบัน
        limit: 10, // จำนวนรายการต่อหน้า
        totalRecords: 0, // จำนวนข้อมูลทั้งหมด
        totalPages: 1, // จำนวนหน้าทั้งหมด
    })  // ตัวแปรเก็บข้อมูลการแบ่งหน้า;

    const totalPagesArray = computed(() => {
        const pages = []; // ประกาศตัวแปรเก็บเลขหน้าที่จะส่งกลับ
        const maxPagesToShow = 5; // กำหนดให้แสดงเลขหน้าสูงสุดแค่ 5 ปุ่ม
        const total = pagination.value.totalPages; // จำนวนหน้าทั้งหมด
        const current = pagination.value.currentPage; // หน้าปัจจุบัน
        let startPage, endPage;  // ตัวแปรเก็บหน้าต้นและหน้าสุดท้ายที่จะโชว์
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

    const fetchPriorities = async () => {
        isLoading.value = true; // เริ่มโหลดข้อมูล
        try {

            const response = await axios.get(`${apiUrl}/admin/priorities`, {
                headers: headers,
                params: {
                    page: pagination.value.currentPage,
                    limit: pagination.value.limit
                }
            });
            const res = response.data.response;

            priorities.value = res.priorities;
            pagination.value.totalRecords = res.totalRecords;
            pagination.value.totalPages = res.totalPages;
            pagination.value.currentPage = res.currentPage;
            pagination.value.limit = res.limit;
        } catch (error) {
            console.error("Error fetching priorities:", error);
        } finally {
            isLoading.value = false; // หยุดโหลดข้อมูล
        }
    }

    const changePage = (page) => {
        if (page >= 1 && page <= pagination.value.totalPages) {
            pagination.value.currentPage = page;
            fetchPriorities();
        }
    };

      const handlehandleToggle = async(priorityData) => {
        const { ID, Name, CanBeReopened } = priorityData;
        if(ID) {
            const confirmUpdateToggle = await swal({
                title: "ยืนยันการเปลี่ยนแปลง?",
                text: `คุณต้องการเปลี่ยนแปลงสถานะ ${Name} หรือไม่?`,
                icon: "warning",
                buttons: true,
                dangerMode: true,
            })
            if(!confirmUpdateToggle) return; // ยกเลิกถ้าไม่ยืนยัน
        }
        try{
            console.log(`${CanBeReopened}`);
            const method = ID ? 'put' : 'post'; // กำหนดวิธีการตามว่ามี ID หรือไม่
            const url = ID ? `${apiUrl}/admin/priorities/${ID}` : `${apiUrl}/admin/priorities`; // กำหนด URL ตามว่ามี ID หรือไม่
            const response = await axios[method](url, { CanBeReopened: CanBeReopened }, { headers }); // ส่งคำขอไปยัง API
            swal("สำเร็จ", `อัพเดทระดับความเร่งด่วน ${Name} เรียบร้อยแล้ว`, "success");
            fetchPriorities(); // ดึงข้อมูลใหม่หลังอัพเดท
        }catch(error){
            console.error('Error updating priority toggle:', error);
            swal('Error', 'ไม่สามารถอัพเดทระดับความเร่งด่วนได้', 'error');
        }
    }

    const handleSavePriority = async (priorityData,closePrioritiesModal) => {
        try{
            if(priorityData.ID === null){
                const confirm = await swal({
                    title: "ยืนยันการบันทึก?",
                    text: "คุณต้องการบันทึกข้อมูลระดับความเร่งด่วนนี้หรือไม่?",
                    icon: "warning",
                    buttons: ["ยกเลิก", "บันทึก"],
                    dangerMode: true,
                })
               if(!confirm) return;
            }
            if(priorityData.ID !== null){
                const confirm = await swal({
                    title: "ยืนยันการอัปเดต?",
                    text: "คุณต้องการอัปเดตข้อมูลระดับความเร่งด่วนนี้หรือไม่?",
                    icon: "warning",
                    buttons: ["ยกเลิก", "อัปเดต"],
                    dangerMode: true,
                })
               if(!confirm) return;
            }
            const method = priorityData.ID ? 'put' : 'post';
            const url = priorityData.ID ? `${apiUrl}/admin/priorities/${priorityData.ID}` : `${apiUrl}/admin/priorities`;
            
            await axios[method](url, {
                name: priorityData.name,
                weight: priorityData.weight,
                icon: priorityData.icon,
                description: priorityData.description
            }, { headers });
            const successMessage = priorityData.ID ? 'อัปเดตระดับความเร่งด่วนเรียบร้อยแล้ว' : 'เพิ่มระดับความเร่งด่วนเรียบร้อยแล้ว';
            swal("สำเร็จ", successMessage, "success");
            fetchPriorities();
            closePrioritiesModal();
            
        }catch(error){
            console.error("Error saving priority:", error);
        }
    }

    const deletePriority = async (priorityId, priorityName) => {
        const confirmDelete = await swal({
            title: "ยืนยันการลบข้อมูล?", 
            text: `คุณกำลังจะลบระดับความเร่งด่วน "${priorityName}" ซึ่งไม่สามารถเรียกคืนได้`,
            icon: "warning",
            buttons: ["ยกเลิก", "ยืนยันการลบ"],    
            dangerMode: true,
        });
        if (!confirmDelete) return;
        try {
            await axios.delete(`${apiUrl}/admin/priorities/${priorityId}`, { headers });
            swal("ลบระดับความเร่งด่วนสำเร็จ", { icon: "success" });
            fetchPriorities();
        } catch (error) {
            swal(`ลบระดับความเร่งด่วนไม่สำเร็จ: ${error}`, { icon: "error" });
        }
    };

    return {
        priorities,
        isLoading,  
        pagination,
        totalPagesArray,
        fetchPriorities,
        changePage,
        handleSavePriority,
        handlehandleToggle,
        deletePriority
    };
};