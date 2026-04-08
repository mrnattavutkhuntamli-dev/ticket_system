<template>
  <Transition name="modal-fade">
    <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4 overflow-x-hidden overflow-y-auto" role="dialog" aria-modal="true">
      <div class="fixed inset-0 bg-slate-900/60 backdrop-blur-[2px] transition-opacity" @click="$emit('close')"></div>

      <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-2xl transform transition-all overflow-hidden flex flex-col border border-gray-100">
        
        <div class="px-8 py-6 border-b border-gray-50 flex items-center justify-between bg-white">
          <div class="flex items-center gap-4">
            <div :class="[
              'shrink-0 w-12 h-12 rounded-xl flex items-center justify-center transition-colors',
              isViewMode ? 'bg-amber-50 text-amber-600' : 'bg-blue-50 text-blue-600'
            ]">
              <i :class="[isViewMode ? 'fa-solid fa-eye' : 'fa-solid fa-pen-to-square', 'text-xl']"></i>
            </div>
            <div>
              <h3 class="text-xl font-bold text-gray-900 leading-tight">{{ modalTitle }}</h3>
              <p class="text-sm text-gray-500 mt-0.5">Manage your organization departments</p>
            </div>
          </div>
          <button @click="$emit('close')" class="text-gray-400 hover:text-gray-600 p-2 hover:bg-gray-100 rounded-full transition-colors">
            <i class="fa-solid fa-xmark text-lg"></i>
          </button>
        </div>

        <div class="px-8 py-8 overflow-y-auto max-h-[65vh]">
          <div class="space-y-6">
            <div class="group">
              <label class="block text-sm font-semibold text-gray-700 mb-2 transition-colors group-focus-within:text-blue-600">
                Department Name <span v-if="!isViewMode" class="text-red-500">*</span>
              </label>
              <div class="relative">
                <input 
                  type="text"
                  v-model="formData.name"
                  :disabled="isViewMode"
                  class="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 transition-all outline-none disabled:bg-gray-100/50 disabled:cursor-not-allowed disabled:text-gray-500"
                  placeholder="e.g. Marketing"
                >
              </div>
            </div>

            <div class="group">
              <label class="block text-sm font-semibold text-gray-700 mb-2 transition-colors group-focus-within:text-blue-600">
                Description
              </label>
              <textarea
                v-model="formData.description"
                :disabled="isViewMode"
                rows="4"
                class="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 transition-all outline-none resize-none disabled:bg-gray-100/50 disabled:cursor-not-allowed"
                placeholder="Briefly describe the department responsibilities..."
              ></textarea>
            </div>
          </div>
        </div>

        <div class="px-8 py-5 bg-gray-50/80 border-t border-gray-100 flex justify-end gap-3">
          <button 
            type="button" 
            @click="$emit('close')"
            class="px-5 py-2.5 text-sm font-semibold text-gray-600 bg-white border border-gray-300 rounded-xl hover:bg-gray-50 hover:text-gray-800 transition-all active:scale-95 shadow-sm"
          >
            Cancel
          </button>

          <button 
            v-if="!isViewMode" 
            type="button" 
            @click="$emit('save')"
            class="px-6 py-2.5 text-sm font-semibold text-white bg-blue-600 rounded-xl hover:bg-blue-700 hover:shadow-lg hover:shadow-blue-500/30 transition-all active:scale-95 flex items-center gap-2"
          >
            <i class="fa-solid fa-floppy-disk"></i>
            {{ isEditMode ? 'Update Changes' : 'Create Department' }}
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

const isViewMode = computed(() => props.formData.Titlemsg === 'view');
const isEditMode = computed(() => props.formData.Titlemsg === 'edit');

const modalTitle = computed(() => {
  if (isViewMode.value) return 'Department Details';
  if (isEditMode.value) return 'Edit Department';
  return 'New Department';
});
</script>

<style scoped>
/* เพิ่ม Animation เวลาเปิด-ปิด Modal */
.modal-fade-enter-active,
.modal-fade-leave-active {
  transition: opacity 0.3s ease;
}

.modal-fade-enter-from,
.modal-fade-leave-to {
  opacity: 0;
}

/* ปรับปรุง Scrollbar ให้ดูเนียนขึ้น */
::-webkit-scrollbar {
  width: 6px;
}
::-webkit-scrollbar-track {
  background: transparent;
}
::-webkit-scrollbar-thumb {
  background: #e2e8f0;
  border-radius: 10px;
}
::-webkit-scrollbar-thumb:hover {
  background: #cbd5e1;
}
</style>