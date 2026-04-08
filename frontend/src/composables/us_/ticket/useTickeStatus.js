import { ref, computed } from 'vue';
import axios from 'axios';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';
import swal from 'sweetalert';

export function useTickeStatus() {
    // ดึงค่า Base URL และ Headers (Token) สำหรับยิง API
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();
    // --- State: ตัวแปรเก็บข้อมูลหลัก ---

    const statuses = ref([]); // เก็บรายการสถานะที่ได้จาก API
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


    const fetchStatuses = async () => {
        isLoading.value = true; // เริ่มโหลดข้อมูล
        try {
            // 
            const params = {
                page: pagination.value.currentPage,
                limit: pagination.value.limit
            }
            
            Object.keys(params).forEach(key => {
                if (params[key] === null || params[key] === undefined) {
                    delete params[key];
                }
            });

            const queryString = new URLSearchParams(params).toString();
            const result = await axios.get(`${apiUrl}/protected/status?${queryString}`, { headers });
            const res_data = result.data.response;

            statuses.value = res_data.statuses || [];

            // console.log(res_data);

            pagination.value.totalRecords = res_data.totalRecords || 0;
            pagination.value.totalPages = res_data.totalPages || 1;
            pagination.value.currentPage = res_data.currentPage || 1;
            pagination.value.limit = res_data.limit || 10;


        } catch (error) {
            console.error('Error fetching statuses:', error);
           
        } finally {
            isLoading.value = false; // โหลดข้อมูลเสร็จ
        }
    };

    // ฟังก์ชันเปลี่ยนหน้า (เมื่อผู้ใช้กดปุ่มเลขหน้า)
    const changePage = (page) => {
        if (page >= 1 && page <= pagination.value.totalPages) {
        pagination.value.currentPage = page;
        fetchStatuses();
        }
    };

    const handlehandleToggle = async(statusData) => {
        const { ID, Name, CanBeReopened } = statusData;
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
            const method = ID ? 'put' : 'post'; // กำหนดวิธีการตามว่ามี ID หรือไม่
            const url = ID ? `${apiUrl}/admin/status/${ID}` : `${apiUrl}/admin/status`; // กำหนด URL ตามว่ามี ID หรือไม่
            const response = await axios[method](url, { CanBeReopened: CanBeReopened }, { headers }); // ส่งคำขอไปยัง API
            console.log(response);
            swal("สำเร็จ", `อัพเดทสถานะ ${Name} เรียบร้อยแล้ว`, "success");
            fetchStatuses(); // ดึงข้อมูลใหม่หลังอัพเดท
        }catch(error){
            console.error('Error updating status toggle:', error);
            swal('Error', 'ไม่สามารถอัพเดทสถานะได้', 'error');
        }
    }

    const handleSave = async(statusData, closeStatusModal) => {
        // console.log('handleSave statusData:', statusData);
        const { ID, name, Icon, Colorstatus, description, SystemCode } = statusData;
        if (!name || name.trim() === '')  return swal("กรุณากรอกข้อมูล", "กรุณาใส่ชื่อสถานะให้ถูกต้อง", { icon: "warning" });
        if ( !Icon || Icon.trim() === '')  return swal("กรุณากรอกข้อมูล", "กรุณาใส่ไอคอนสถานะให้ถูกต้อง", { icon: "warning" });
        if ( !Colorstatus || Colorstatus.trim() === '')  return swal("กรุณากรอกข้อมูล", "กรุณาใส่สีสถานะให้ถูกต้อง", { icon: "warning" });
        if (ID) {
            const confirmEdit = await swal({
                title: "ยืนยันการแก้ไข?",
                text: `คุณแน่ใจที่จะบันทึกการแก้ไขสถานะ "${name}" หรือไม่!`,
                icon: "warning",
                buttons: ["ยกเลิก", "ยืนยัน"],
                dangerMode: true,
            });
            if (!confirmEdit) return; // ยกเลิกถ้าไม่ยืนยัน
        }   
        try{
            const payload = {
                name: name,
                Icon: Icon,
                Colorstatus: Colorstatus,
                Description: description,
                SystemCode: Number(SystemCode),
            }
            console.log('Payload to save:', payload);
            const method = ID ? 'put' : 'post'; // กำหนดวิธีการตามว่ามี ID หรือไม่
            const url = ID ? `${apiUrl}/admin/status/${ID}` : `${apiUrl}/admin/status`; // กำหนด URL ตามว่ามี ID หรือไม่
            await axios[method](url, payload, { headers }); // ส่งคำขอไปยัง API
            const successMessage = ID ? 'แก้ไขสถานะสำเร็จ' : 'สร้างสถานะสำเร็จ'; // กำหนดข้อความสำเร็จตามว่ามี ID หรือไม่
            swal(successMessage, { icon: "success" });
            closeStatusModal()
            fetchStatuses(); // โหลดข้อมูลใหม่
        }catch(error){
            console.log(`SAVE Status Error: ${error}`)
            return swal(`เกิดข้อผิดพลาดในการบันทึกข้อมูล: ${error}`, { icon: "error" });
        }
    }

    const deleteStatus = async (statusId, statusName) => {
        const confirmDelete = await swal({
            title: "ยืนยันการลบข้อมูล?", 
            text: `คุณกำลังจะลบสถานะ "${statusName}" ซึ่งไม่สามารถเรียกคืนได้`,
            icon: "warning",
            buttons: ["ยกเลิก", "ยืนยันการลบ"],    
            dangerMode: true,
        });
        if (!confirmDelete) return;
        try {
            await axios.delete(`${apiUrl}/admin/status/${statusId}`, { headers });
            swal("ลบสถานะสำเร็จ", { icon: "success" });
            fetchStatuses();
        } catch (error) {
            swal(`ลบสถานะไม่สำเร็จ: ${error}`, { icon: "error" });
        }
    };
    const resetPageAndFetch = () => {
        pagination.value.currentPage = 1;
        fetchStatuses();
    }

    return {
        statuses,
        isLoading,
        pagination,
        totalPagesArray,
        fetchStatuses,
        changePage,
        handleSave,
        handlehandleToggle,
        deleteStatus,
    };
}