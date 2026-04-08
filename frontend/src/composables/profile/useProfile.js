// @/composables/profile/useProfile.js
import { ref } from "vue";
import { useRouter } from 'vue-router';
import axios from "axios";
import apiBaseUrl, { getAuthHeaders } from "@/composables/getServerApi";
import swal from "sweetalert";

export function useProfile() {
  const apiUrl = apiBaseUrl();
  const headers = getAuthHeaders();
  const router = useRouter();

  const isloading = ref(false);
  const useData = ref({
    name: "",
    role: "",
  });

  const fetchProfile = async () => {
    const sessionRaw = sessionStorage.getItem("userLogin");
    if (!sessionRaw) return;
    
    isloading.value = true;
    try {
      const sessionUser = JSON.parse(sessionRaw);
      // Set ค่าเริ่มต้นจาก Session ก่อนระหว่างรอ API
      useData.value.name = sessionUser.name || "User";
      useData.value.role = sessionUser.role || "Role";

      const resp = await axios.get(
        `${apiUrl}/protected/users/${sessionUser.user_id}`,
        { headers }
      );
      
      if (resp.data && resp.data.response) {
        useData.value.name = resp.data.response.Name;
        useData.value.role = resp.data.response.Role;
      }
    } catch (error) {
      console.error("Fetch profile error:", error);
    } finally {
      isloading.value = false;
    }
  };

  const logout = async () => {
    const confirm = await swal({
      title: "ยืนยันการออกจากระบบ?",
      text: "คุณต้องการออกจากระบบใช่หรือไม่",
      icon: "warning",
      buttons: ["ยกเลิก", "ออกจากระบบ"],
      dangerMode: true,
    });

    if (!confirm) return;

    try {
      const response = await axios.post(`${apiUrl}/logout`, {}, { headers });
      if (response.status === 200) {
        sessionStorage.removeItem("userLogin");
        router.push({ name: "Login" });
      }
    } catch (error) {
      console.log(`Logout error: ${error}`);
      // กรณี API logout พัง ก็ควรให้ลบ session และออกไปหน้า Login เพื่อความปลอดภัย
      sessionStorage.removeItem("userLogin");
      router.push({ name: "Login" });
    }
  };

  return {
    isloading,
    useData,
    fetchProfile,
    logout
  };
}