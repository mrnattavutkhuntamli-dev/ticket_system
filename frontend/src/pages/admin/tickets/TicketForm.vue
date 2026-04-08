<template>
  <div class="max-w-4xl mx-auto p-6 bg-white shadow-lg rounded-xl border border-gray-100 mt-10">
    <div class="mb-8 border-b pb-4">
      <h2 class="text-2xl font-bold text-gray-800">สร้างตั๋วแจ้งซ่อมใหม่</h2>
      <p class="text-gray-500 text-sm">กรุณาเลือกหมวดหมู่และกรอกรายละเอียดอาการเสีย</p>
    </div>

    <form @submit.prevent="handleSubmit" class="space-y-6">
      <div>
        <label class="block text-sm font-semibold text-gray-700 mb-1">หัวข้อแจ้งซ่อม *</label>
        <input 
          v-model="form.title" 
          type="text" 
          placeholder="เช่น แอร์ห้องประชุม A ไม่เย็น"
          class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 outline-none transition"
          required
        />
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div>
          <label class="block text-sm font-semibold text-gray-700 mb-1">หมวดหมู่ (Category) *</label>
          <select 
            v-model.number="form.category_id" 
            class="w-full px-3 py-2 border rounded-lg bg-white focus:ring-2 focus:ring-blue-500 outline-none"
            required
          >
            <option value="" disabled>-- เลือกหมวดหมู่ --</option>
            <option v-for="cat in ticketCats" :key="cat.ID || cat.id" :value="cat.ID || cat.id">
              {{ cat.Name || cat.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="block text-sm font-semibold text-gray-700 mb-1">ความสำคัญ *</label>
          <select 
            v-model.number="form.priority_id" 
            class="w-full px-3 py-2 border rounded-lg bg-white focus:ring-2 focus:ring-blue-500 outline-none"
            required
          >
            <option value="" disabled>-- เลือกระดับความสำคัญ --</option>
            <option v-for="p in ticketPriorities" :key="p.ID || p.id" :value="p.ID || p.id">
              {{ p.Name || p.name }}
            </option>
          </select>
        </div>
      </div>

      <div>
        <label class="block text-sm font-semibold text-gray-700 mb-1">รายละเอียดอาการเสีย</label>
        <textarea 
          v-model="form.description" 
          rows="4" 
          placeholder="ระบุรายละเอียดเพิ่มเติมเพื่อความรวดเร็วในการซ่อม..."
          class="w-full px-4 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 outline-none transition"
        ></textarea>
      </div>

      <div class="flex justify-end space-x-3 pt-4 border-t">
        <button 
          type="button" 
          @click="resetForm"
          class="px-6 py-2 border rounded-lg text-gray-600 hover:bg-gray-50 transition active:scale-95"
        >
          ยกเลิก
        </button>
        <button 
          type="submit" 
          class="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 shadow-md transition active:scale-95 disabled:bg-blue-300 disabled:cursor-not-allowed"
          :disabled="isInitialLoading || isSubmitting"
        >
          <span v-if="isSubmitting">กำลังบันทึก...</span>
          <span v-else>สร้างรายการแจ้งซ่อม</span>
        </button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import axios from 'axios';
import swal from 'sweetalert';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';
import { useTicketCat } from '@/composables/ticket/useTicketCat';
import { useTicketPriorities } from '@/composables/ticket/useTicketPriorities';

// Composables
const { ticketCats, fetchTicketCats } = useTicketCat();
const { ticketPriorities, fetchTicketPriorities } = useTicketPriorities();

// Local States
const isInitialLoading = ref(true);
const isSubmitting = ref(false);
const router = useRouter();

const form = ref({
  title: '',
  description: '',
  category_id: '', 
  priority_id: '', 
  status_id: 1, // ค่าเริ่มต้นคือ 'New'
});

const handleSubmit = async () => {
  // 1. Validation เบื้องต้น
  if (!form.value.category_id || !form.value.priority_id) {
    return swal("กรุณาเลือกข้อมูลให้ครบ", "หมวดหมู่และความสำคัญจำเป็นต้องระบุ", "warning");
  }

  const confirm = await swal({
    title: "ยืนยันการสร้างตั๋ว?",
    text: "ระบบจะแจ้งเตือนช่างทันทีหลังจากคุณบันทึก",
    icon: "info",
    buttons: ["ยกเลิก", "ตกลง"],
  });
  if (!confirm) return;
  // 2. ส่งข้อมูลไป Backend
  isSubmitting.value = true;
  try {
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();
    const results = await axios.post(`${apiUrl}/admin/tickets`, form.value, { headers });
    if (results.status === 201) {
      swal("สำเร็จ!", "สร้างรายการแจ้งซ่อมเรียบร้อยแล้ว", "success");
      resetForm();
      // หน่วงเวลาเล็กน้อยก่อนเปลี่ยนหน้า
      setTimeout(() => {
        router.push('/admin/tickets');
      }, 1000);
    } else {
      swal("เกิดข้อผิดพลาด", "ไม่สามารถบันทึกข้อมูลได้", "error");
    }
  } catch (error) {
    console.error("Submit Error:", error);
    const errorMsg = error.response?.data?.message || "ไม่สามารถบันทึกข้อมูลได้";
    swal("เกิดข้อผิดพลาด", errorMsg, "error");
  } finally {
    isSubmitting.value = false;
  }
};

const resetForm = () => {
  form.value = {
    title: '',
    description: '',
    category_id: '',
    priority_id: '',
    status_id: 1,
  };
};

onMounted(async () => {
  isInitialLoading.value = true;
  // ใช้ Promise.all เพื่อให้โหลดข้อมูลทั้งสองอย่างพร้อมกัน (ลดเวลาโหลดหน้าจอ)
  await Promise.all([
    fetchTicketCats(),
    fetchTicketPriorities()
  ]);
  isInitialLoading.value = false;
});
</script>