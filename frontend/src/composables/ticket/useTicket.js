
import { ref, computed } from 'vue';
import axios from 'axios';
import swal from 'sweetalert';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';


export function useTicket() {
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();

    // state เก็บตั๋ว
    const tickets = ref([]);
    const officers = ref([]);
    const isLoading = ref(false);

    const filters = ref({
        search: '',
        status: '',
        priority: '',
        limit: 10,
    })

     // Pagination
    const pagination = ref({
        currentPage: 1,
        limit: 10,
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


    const fetchOfficer = async() => {
        const results = await axios.get(`${apiUrl}/admin/users/officer`, {headers})
        const data = results.data.response;
        officers.value = data;
    }
    
    const fetchTickets = async () => {
        isLoading.value = true; // เริ่มโหลดข้อมูล
        try {
            const params = {
                ...filters.value,
                page: pagination.value.currentPage,
                limit: filters.value.limit,
            }
            // console.log(params)
            // ลบพารามิเตอร์ที่มีค่าว่าง 
            Object.keys(params).forEach(
                (key) => params[key] === "" && delete params[key]
            );

            const query = new URLSearchParams(params).toString();
            const results = await axios.get(`${apiUrl}/admin/tickets?${query}`, { headers });
            const data = results.data.response;
            tickets.value = data.tickets || [];

            // อัพเดตข้อมูล pagination
            pagination.value.totalRecords = data.total_records;
            pagination.value.totalPages = data.total_pages;
            pagination.value.currentPage = data.current_page;
            pagination.value.limit = data.limit;


        }catch (error) {
            console.error("Error fetching tickets:", error);
            isLoading.value = false; // โหลดข้อมูลเสร็จสิ้น
        }finally {
            isLoading.value = false; // โหลดข้อมูลเสร็จสิ้น
        }
    }
    const changePage = (page) => {
        if(page >=1 && page <= pagination.value.totalPages) {
            pagination.value.currentPage = page
            fetchTickets()
        }
    }
    const handleSaveTicket = async(data, closeModal) => {
        try {
            if (data.ID) {
                // console.log('update ticket')
                await axios.put(`${apiUrl}/admin/tickets/${data.ID}`, data, { headers });
            } else {
                await axios.post(`${apiUrl}/admin/tickets`, data, { headers });
            }
            const successMsg = data.ID ? "แก้ไขข้อมูลสำเร็จ" : "เพิ่มข้อมูลสำเร็จ";
            swal(successMsg, { icon: "success" });
            await fetchTickets();
            closeModal();
        } catch (error) {
            console.error('Error saving ticket:', error);
        }
    }

    const handleDeleteTicket = async(ticketId,ticketName) => {
        const confirm = await swal({
            title:`คุณแน่ใจหรือไม่ที่ต้องกาารลบข้อมูล ${ticketName}`,
            text:"การลบใบแจ้งซ่อมนี้จะไม่สามารถกู้คืนได้",
            icon:"warning",
            buttons:["ยกเลิก","ยืนยันการลบ"],
            dangerMode: true
        });
        if (!confirm) return null;

        try{
            await axios.delete(`${apiUrl}/admin/tickets/${ticketId}`,{headers})
            swal(`ลบข้อมูลสำเร็จ`,{icon:"success"})
            fetchTickets()
        }catch(error) {
            console.log(`Error delete ticket: ${error}`)
            swal("ไม่สามารถลบข้อมูลนี้ได้",{icon:"error"})
        }
    }


    const clearSearchTimeout = () => {
        if (searchTimeout) {
            clearTimeout(searchTimeout);
            searchTimeout = null;
        }
    }
    const resetPageAndFetch = () => {
        pagination.value.currentPage = 1;
        fetchTickets();
    };
    

    return {
        isLoading,
        tickets,
        officers,
        filters,
        pagination,
        changePage,
        totalPagesArray,
        resetPageAndFetch,
        fetchTickets,
        fetchOfficer,
        clearSearchTimeout,
        handleSaveTicket,
        handleDeleteTicket
    }
}