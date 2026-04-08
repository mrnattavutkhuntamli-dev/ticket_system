import { ref, computed } from 'vue';
import axios from 'axios';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';
import swal from 'sweetalert';

export function getMonthAndYear() {
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();

    // --- State ---
    const isloading = ref(false);
    const reportData = ref([]);
    const summaryCounts = ref({}); // ใช้ {} เพราะเป็น Object ข้อมูลสรุป

    const currentDate = new Date();
    const currentMonth = ref(currentDate.getMonth() + 1);
    const currentYear = ref(currentDate.getFullYear());

    const filters = ref({
        Month: currentMonth.value, // ใช้ตัวใหญ่ตามที่ Backend (Go) ต้องการ
        Year: currentYear.value,
        limit: 10,
        page: 1
    });

    const pagination = ref({
        currentPage: 1,
        limit: 10,
        totalRecords: 0,
        totalPages: 1,
    });

    // --- Computed: สร้างเลขหน้า Pagination ---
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
        for (let i = startPage; i <= endPage; i++) { pages.push(i); }
        return pages;
    });

    const monthNames = [
        { value: 1, label: 'มกราคม' }, { value: 2, label: 'กุมภาพันธ์' },
        { value: 3, label: 'มีนาคม' }, { value: 4, label: 'เมษายน' },
        { value: 5, label: 'พฤษภาคม' }, { value: 6, label: 'มิถุนายน' },
        { value: 7, label: 'กรกฎาคม' }, { value: 8, label: 'สิงหาคม' },
        { value: 9, label: 'กันยายน' }, { value: 10, label: 'ตุลาคม' },
        { value: 11, label: 'พฤศจิกายน' }, { value: 12, label: 'ธันวาคม' },
    ];

    const monthLabel = computed(() =>
        monthNames.find(m => m.value === Number(filters.value.Month))?.label || ''
    );

    const yearOptions = [];
    const thisYear = new Date().getFullYear();
    for (let i = 0; i < 5; i++) { yearOptions.push(thisYear - i); }

    // --- Function: เรียก API ---
    const fetchReport = async () => {
        isloading.value = true;
        try {
            const url = `${apiUrl}/admin/report/month`;
            // ส่ง filters เข้าไปเป็น params (axios จะแปลงเป็น ?Month=x&Year=y ให้เอง)
            const response = await axios.get(url, { 
                params: {
                    ...filters.value,
                    page: pagination.value.currentPage // ใช้หน้าปัจจุบันจาก pagination state
                }, 
                headers 
            });

            const payload = response.data;
            if (payload.message === "successfully!") {
                reportData.value = payload.response.tickets || [];
                console.log(reportData)
                // อัปเดต Pagination State
                pagination.value.currentPage = payload.response.summary.CurrentPage;
                pagination.value.totalPages = payload.response.summary.TotalPages;
                pagination.value.totalRecords = payload.response.summary.TotalRecords;

                // อัปเดตข้อมูลสรุปจำนวนตั๋ว
                summaryCounts.value = payload.response.summary;
            }else {
                console.log('eee');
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
        reportData,
        summaryCounts,
        filters,
        pagination,
        totalPagesArray,
        monthNames,
        monthLabel,
        yearOptions,
        fetchReport
    };
}