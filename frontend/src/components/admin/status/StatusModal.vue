<template>
  <Transition name="modal-bounce">
    <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4" role="dialog" aria-modal="true">
      <div class="fixed inset-0 bg-slate-900/60 backdrop-blur-[3px] transition-opacity" @click="$emit('close')"></div>

      <div class="relative bg-white rounded-3xl shadow-2xl w-full max-w-2xl max-h-[90vh] z-10 transform transition-all overflow-hidden flex flex-col border border-white/20">
        
        <div class="px-8 pt-8 pb-6 border-b border-gray-50 bg-white">
          <div class="flex items-center gap-5">
            <div class="shrink-0 w-14 h-14 rounded-2xl bg-gradient-to-br from-blue-500 to-indigo-600 flex items-center justify-center shadow-xl shadow-blue-500/25">
              <i class="fa-solid fa-sliders text-white text-xl"></i>
            </div>

            <div class="flex-1">
              <h3 class="text-2xl font-extrabold text-gray-900 tracking-tight">{{ modalTitle }}</h3>
              <p class="text-sm text-gray-500 font-medium">System Status Configuration</p>
            </div>

            <button @click="$emit('close')" class="w-10 h-10 flex items-center justify-center rounded-full text-gray-400 hover:bg-gray-100 hover:text-gray-600 transition-all">
              <i class="fa-solid fa-times text-lg"></i>
            </button>
          </div>
        </div>

        <div class="px-8 py-6 overflow-y-auto flex-1 custom-scrollbar">
          <div class="space-y-6">
            
            <div class="group">
              <label class="block text-sm font-bold text-gray-700 mb-2 group-focus-within:text-blue-600 transition-colors">
                ชื่อสถานะ <span v-if="!isViewMode" class="text-red-500">*</span>
              </label>
              <input 
                type="text"
                v-model="formData.name"
                :disabled="isViewMode"
                class="w-full bg-gray-50/50 border border-gray-200 rounded-xl py-3 px-4 text-gray-900 placeholder-gray-400 focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 transition-all outline-none disabled:bg-gray-100/80 disabled:cursor-not-allowed"
                placeholder="เช่น Success, Pending, Warning">
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div>
                <label class="block text-sm font-bold text-gray-700 mb-2">ไอคอน <span v-if="!isViewMode" class="text-red-500">*</span></label>
                <div class="relative group">
                  <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-gray-400 group-focus-within:text-blue-500 transition-colors">
                    <i class="fa-solid fa-icons"></i>
                  </div>
                  <input 
                    type="text"
                    v-model="formData.Icon"
                    :disabled="isViewMode"
                    class="w-full bg-gray-50/50 border border-gray-200 rounded-xl py-3 pl-11 pr-4 text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all disabled:bg-gray-100"
                    placeholder="fa-solid fa-check">
                </div>
                <p class="text-[11px] text-gray-400 mt-1.5 ml-1 italic">Ex: fa-solid fa-circle</p>
              </div>

              <div>
                <label class="block text-sm font-bold text-gray-700 mb-2">สีข้อความ/พื้นหลัง <span v-if="!isViewMode" class="text-red-500">*</span></label>
                <div class="relative group">
                  <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-gray-400 group-focus-within:text-blue-500 transition-colors">
                    <i class="fa-solid fa-palette"></i>
                  </div>
                  <input 
                    type="text"
                    v-model="formData.Colorstatus"
                    :disabled="isViewMode"
                    class="w-full bg-gray-50/50 border border-gray-200 rounded-xl py-3 pl-11 pr-4 text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all disabled:bg-gray-100"
                    placeholder="text-green-600 bg-green-100">
                </div>
                <p class="text-[11px] text-gray-400 mt-1.5 ml-1 italic">Tailwind color classes</p>
              </div>
            </div>

            <div class="w-full ">
              <label class="block text-sm font-bold text-gray-700 mb-2">รหัสระบบ (Code)</label>
              <div class="relative group">
                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-gray-400 group-focus-within:text-blue-500 transition-colors">
                  <i class="fa-solid fa-terminal"></i>
                </div>
                <input 
                  type="number"
                  v-model="formData.SystemCode"
                  :disabled="isViewMode"
                  class="w-full bg-gray-50/50 border border-gray-200 rounded-xl py-3 pl-11 pr-4 text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all"
                  placeholder="200, 404, ACTIVE">
              </div>
            </div>

            <div>
              <label class="block text-sm font-bold text-gray-700 mb-2">คำอธิบายเพิ่มเติม</label>
              <textarea
                v-model="formData.description"
                :disabled="isViewMode"
                rows="3" 
                class="w-full bg-gray-50/50 border border-gray-200 rounded-xl py-3 px-4 text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 transition-all outline-none resize-none disabled:bg-gray-100"
                placeholder="ระบุรายละเอียดการใช้งานสถานะนี้..."></textarea>
            </div>
          </div>
        </div>

        <div class="px-8 py-5 bg-gray-50/80 border-t border-gray-100 flex justify-end gap-3 shrink-0">
          <button 
            type="button" 
            @click="$emit('close')"
            class="px-6 py-2.5 text-sm font-bold text-gray-500 bg-white border border-gray-200 rounded-xl hover:bg-gray-50 hover:text-gray-700 transition-all active:scale-95 shadow-sm">
            ยกเลิก
          </button>

          <button 
            v-if="!isViewMode" 
            type="button" 
            @click="$emit('save')"
            class="px-8 py-2.5 text-sm font-bold text-white bg-gradient-to-r from-blue-600 to-indigo-600 rounded-xl hover:from-blue-700 hover:to-indigo-700 shadow-lg shadow-blue-500/25 transition-all active:scale-95 flex items-center gap-2">
            <i class="fa-solid fa-check"></i>
            {{ isEditMode ? 'บันทึกการแก้ไข' : 'ยืนยันสร้างสถานะ' }}
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
    isOpen: Boolean,
    formData: Object,
    errors: Object
});

defineEmits(['close', 'save']);
const isViewMode = computed(() => props.formData.Titlemsg === 'view')
const isEditMode = computed(() => props.formData.Titlemsg === 'edit');

const modalTitle = computed(() => {
    if (isViewMode.value) return 'Status Preview';
    if (isEditMode.value) return 'Update Status';
    return 'New System Status';
});
</script>

<style scoped>
.modal-bounce-enter-active {
  transition: all 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.modal-bounce-leave-active {
  transition: all 0.2s ease-in;
}
.modal-bounce-enter-from {
  opacity: 0;
  transform: scale(0.9) translateY(20px);
}
.modal-bounce-leave-to {
  opacity: 0;
  transform: scale(0.95);
}

.custom-scrollbar::-webkit-scrollbar {
  width: 5px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: transparent;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background: #e5e7eb;
  border-radius: 10px;
}
</style>