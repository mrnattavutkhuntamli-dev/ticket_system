<template>
  <Transition name="modal-fade">
    <div
      v-if="isOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 sm:p-6 overflow-hidden"
      role="dialog"
      aria-modal="true"
    >
      <div
        class="fixed inset-0 bg-slate-900/60 backdrop-blur-[2px] transition-opacity duration-300"
        @click="$emit('close')"
      ></div>

      <div
        class="relative bg-white rounded-4xl shadow-2xl w-full max-w-2xl z-10 transform transition-all flex flex-col border border-gray-100 max-h-[90vh]"
      >
        <div class="px-8 py-6 border-b border-gray-50 flex items-center justify-between bg-linear-to-br from-white to-gray-50/50 rounded-t-4xl">
          <div class="flex items-center gap-4">
            <div
              :class="[
                'w-12 h-12 rounded-2xl flex items-center justify-center transition-all shadow-sm',
                isViewMode ? 'bg-indigo-50 text-indigo-600' : 'bg-blue-50 text-blue-600',
              ]"
            >
              <i :class="[isViewMode ? 'fa-solid fa-file-invoice' : 'fa-solid fa-pen-nib', 'text-xl']"></i>
            </div>
            <div>
              <h3 class="text-xl font-bold text-gray-900 tracking-tight leading-none">
                {{ modalTitle }}
              </h3>
              <p class="text-[10px] text-gray-400 uppercase tracking-widest font-bold mt-1.5 flex items-center gap-1.5">
                <span class="w-1.5 h-1.5 rounded-full bg-blue-400"></span>
                Support Ticketing System
              </p>
            </div>
          </div>
          <button
            @click="$emit('close')"
            class="group bg-gray-50 text-gray-400 hover:text-red-500 hover:bg-red-50 p-2 rounded-full transition-all duration-300"
          >
            <i class="fa-solid fa-xmark text-lg group-hover:rotate-90 transition-transform"></i>
          </button>
        </div>

        <div class="p-8 overflow-y-auto overflow-x-hidden scrollbar-thin scrollbar-thumb-gray-200">
          <div class="space-y-7" v-if="formData">
            
            <div class="grid grid-cols-1 gap-5">
              <div class="flex items-center gap-2 mb-1">
                <div class="h-4 w-1 bg-blue-500 rounded-full"></div>
                <h4 class="text-xs font-bold text-gray-400 uppercase tracking-wider">ข้อมูลรายละเอียด</h4>
              </div>

              <div class="space-y-2">
                <label class="text-[13px] font-semibold text-gray-700 ml-1">หัวข้อแจ้งซ่อม</label>
                <input
                  type="text"
                  v-model="formData.title"
                  :disabled="isViewMode"
                  placeholder="เช่น คอมพิวเตอร์เปิดไม่ติด, อินเทอร์เน็ตใช้งานไม่ได้"
                  class="w-full border border-gray-200 rounded-xl py-3 px-4 bg-gray-50/30 text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/5 focus:border-blue-500 transition-all outline-none disabled:bg-gray-100/50 disabled:text-gray-500 disabled:border-gray-50"
                />
              </div>

              <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <div class="space-y-2">
                  <label class="text-[13px] font-semibold text-gray-700 ml-1">หมวดหมู่</label>
                  <select 
                    v-model="formData.category_id" 
                    :disabled="isViewMode" 
                    class="w-full border border-gray-200 rounded-xl py-3 px-4 bg-gray-50/30 text-gray-900 focus:bg-white outline-none disabled:bg-gray-100/50 transition-all appearance-none cursor-pointer"
                  >
                    <option :value="null" disabled>เลือกหมวดหมู่</option>
                    <option v-for="cat in ticketCats" :key="cat.ID" :value="cat.ID">{{ cat.Name }}</option>
                  </select>
                </div>

                <div class="space-y-2">
                  <label class="text-[13px] font-semibold text-gray-700 ml-1">ความสำคัญ</label>
                  <select 
                    v-model="formData.priority_id" 
                    :disabled="isViewMode" 
                    :class="[
                      'w-full border border-gray-200 rounded-xl py-3 px-4 bg-gray-50/30 text-gray-900 focus:bg-white outline-none disabled:bg-gray-100/50 transition-all appearance-none cursor-pointer font-medium',
                      formData.priority_id === 3 ? 'text-red-600' : formData.priority_id === 2 ? 'text-orange-600' : ''
                    ]"
                  >
                    <option :value="null" disabled>เลือกระดับความสำคัญ</option>
                    <option v-for="p in priorities" :key="p.ID" :value="p.ID">{{ p.Name }}</option>
                  </select>
                </div>
              </div>

              <div class="space-y-2">
                <label class="text-[13px] font-semibold text-gray-700 ml-1">รายละเอียด</label>
                <textarea
                  v-model="formData.description"
                  :disabled="isViewMode"
                  rows="4"
                  placeholder="อธิบายอาการเสียเบื้องต้น..."
                  class="w-full border border-gray-200 rounded-xl py-3 px-4 bg-gray-50/30 text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/5 focus:border-blue-500 transition-all outline-none resize-none disabled:bg-gray-100/50"
                ></textarea>
              </div>
            </div>

            <div v-if="isEditMode || isViewMode" class="pt-6 border-t border-gray-100 space-y-5">
              <div class="flex items-center gap-2 mb-1">
                <div class="h-4 w-1 bg-orange-500 rounded-full"></div>
                <h4 class="text-xs font-bold text-gray-400 uppercase tracking-wider">สำหรับเจ้าหน้าที่</h4>
              </div>

              <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
                <div class="space-y-2">
                  <label class="text-[13px] font-semibold text-gray-700 ml-1">สถานะตั๋ว</label>
                  <select 
                    v-model="formData.status_id" 
                    :disabled="isViewMode" 
                    class="w-full border border-gray-200 rounded-xl py-3 px-4 bg-white text-gray-900 shadow-sm focus:ring-4 focus:ring-orange-500/5 focus:border-orange-500 outline-none disabled:bg-gray-100/50 transition-all font-bold"
                  >
                    <option v-for="st in status_ticket" :key="st.ID" :value="st.ID">{{ st.Name }}</option>
                  </select>
                </div>

                <div class="space-y-2">
                  <label class="text-[13px] font-semibold text-gray-700 ml-1">มอบหมายช่าง</label>
                  <select 
                    v-model="formData.assigned_to" 
                    :disabled="isViewMode" 
                    class="w-full border border-gray-200 rounded-xl py-3 px-4 bg-gray-50/30 text-gray-900 focus:bg-white outline-none disabled:bg-gray-100/50 transition-all"
                  >
                    <option :value="null">-- ยังไม่ได้มอบหมาย --</option>
                    <option v-for="st in office_ticket" :key="st.id" :value="st.id">{{ st.name }} —— {{ getWorkloadStatus(st.total) }}</option>
                  </select>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="px-8 py-5 bg-gray-50/80 border-t border-gray-100 flex items-center justify-end gap-3 rounded-b-4xl">
          <button
            type="button"
            @click="$emit('close')"
            class="px-6 py-2.5 text-sm font-bold text-gray-500 hover:text-gray-800 transition-colors"
          >
            ปิดหน้าต่าง
          </button>

          <button
            v-if="!isViewMode"
            type="button"
            @click="$emit('save')"
            class="px-8 py-2.5 text-sm font-bold text-white bg-blue-600 rounded-2xl hover:bg-blue-700 shadow-lg shadow-blue-200 active:scale-[0.97] transition-all flex items-center gap-2"
          >
            <i class="fa-solid fa-check-circle"></i>
            {{ isEditMode ? "บันทึกข้อมูล" : "สร้างรายการใหม่" }}
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { computed } from "vue";

const props = defineProps({
  isOpen: Boolean,
  formData: Object,
  ticketCats: { type: Array, default: () => [] },
  priorities: { type: Array, default: () => [] },
  status_ticket: { type: Array, default: () => [] },
  office_ticket: { type: Array, default: () => [] }
});

defineEmits(["close", "save"]);

const isViewMode = computed(() => props.formData?.mode === "view");
const isEditMode = computed(() => props.formData?.mode === "edit");

const modalTitle = computed(() => {
  if (isViewMode.value) return "รายละเอียดตั๋วรับเรื่อง";
  if (isEditMode.value) return "แก้ไขสถานะตั๋ว";
  return "เปิดตั๋วแจ้งซ่อมใหม่";
});
const getWorkloadStatus = (total) => {
  if (total === 0) return '🟢 ว่างมาก';
  if (total <= 3) return `🟡 ${total} งาน`;
  return `🔴 งานเยอะ (${total})`;
};
</script>

<style scoped>
/* Animations */
.modal-fade-enter-active {
  transition: all 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.modal-fade-leave-active {
  transition: all 0.2s ease-in;
}
.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
  transform: scale(0.96) translateY(10px);
}

/* Custom Select Arrow - เนื่องจากไม่ได้ใช้ @apply เราเลยใส่ SVG เป็น Background */
select {
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' fill='none' viewBox='0 0 24 24' stroke='%2394a3b8'%3E%3Cpath stroke-linecap='round' stroke-linejoin='round' stroke-width='2' d='M19 9l-7 7-7-7'%3E%3C/path%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 1rem center;
  background-size: 1.25rem;
}
</style>