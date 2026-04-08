import { ref } from 'vue';
import axios from 'axios';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';

export function useTicketPriorities() {
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();
    
    const ticketPriorities = ref([]);
    const isLoading = ref(false);
    const error = ref(null);

    const fetchTicketPriorities = async () => {
        isLoading.value = true;
        error.value = null;
        try {
            // ใส่ pagination limit เยอะๆ เพื่อให้ได้หมวดหมู่ทั้งหมดในหน้าเดียว
            const response = await axios.get(`${apiUrl}/admin/priorities?limit=100`, {
                headers: headers
            });
            
            // เช็คโครงสร้าง Response (Go Fiber มักจะส่งหุ้มมาหลายชั้น)
            // ลองเช็ค Console ดูว่า Data จริงอยู่ที่ไหน
            const data = response.data.response?.priorities || response.data.priorities || response.data;
            ticketPriorities.value = Array.isArray(data) ? data : [];
            
            // console.log('Fetched Priorities:', ticketPriorities.value);
        } catch (err) {
            console.error('Error fetching ticket priorities:', err);
            error.value = err.response?.data?.message || 'ไม่สามารถดึงข้อมูลหมวดหมู่ได้';
        } finally {
            isLoading.value = false;
        }
    };

    return {
        ticketPriorities,
        isLoading,
        error,
        fetchTicketPriorities
    };
}