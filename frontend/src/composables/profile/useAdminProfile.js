import { ref } from "vue";
import { useRouter } from 'vue-router';
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";
import swal from "sweetalert";

export function useAdminProfile() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();
  const router = useRouter();

  const isloading = ref(false);
  const totalTickets = ref(0);
  const useData = ref({
    name: "Admin",
    role: "Administrator",
  });

  // ฟังก์ชันดึงโปรไฟล์
  const fetchProfile = async () => {
    const sessionRaw = sessionStorage.getItem("userLogin");
    if (!sessionRaw) return;
    try {
      const sessionUser = JSON.parse(sessionRaw);
      useData.value.name = sessionUser.name || "Admin";
      useData.value.role = sessionUser.role || "Admin";

      const resp = await axios.get(`${apiUrl}/admin/users/${sessionUser.user_id}`, { headers });
      if (resp.data && resp.data.response) {
        useData.value.name = resp.data.response.Name;
        useData.value.role = resp.data.response.Role;
      }
    } catch (error) {
      console.error("Failed to fetch session:", error);
    }
  };

  // ฟังก์ชันดึงจำนวน Ticket
  const fetchTotalTickets = async () => {
    if (document.hidden) return; // ไม่ดึงถ้า Tab ถูกพับไว้
    try {
      const resp = await axios.get(`${apiUrl}/admin/tickets/summary`, { headers });
      if (resp.data) {
        totalTickets.value = resp.data.total !== undefined ? resp.data.total : resp.data;
      }
    } catch (error) {
      console.error("Failed to fetch tickets summary:", error);
    }
  };

  const handleLogout = async () => {
    const confirm = await swal({
      title: "ยืนยันการออกจากระบบ?",
      icon: "warning",
      buttons: ["ยกเลิก", "ออกจากระบบ"],
      dangerMode: true,
    });
    if (!confirm) return;

    try {
      await axios.post(`${apiUrl}/logout`, {}, { headers });
    } finally {
      sessionStorage.removeItem("userLogin");
      router.push({ name: 'Login' });
    }
  };

  return {
    useData,
    totalTickets,
    isloading,
    fetchProfile,
    fetchTotalTickets,
    handleLogout
  };
}