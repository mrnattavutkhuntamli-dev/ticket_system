<template>
  <Transition name="modal-fade">
    <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4 overflow-x-hidden overflow-y-auto" role="dialog">
      <div class="fixed inset-0 bg-slate-900/60 backdrop-blur-[2px]" @click="$emit('close')"></div>

      <div class="relative bg-white rounded-[2rem] shadow-2xl w-full max-w-2xl transform transition-all overflow-hidden flex flex-col border border-gray-100">
        
        <div class="px-8 py-6 border-b border-gray-50 flex items-center justify-between bg-gradient-to-r from-white to-gray-50/50">
          <div class="flex items-center gap-4">
            <div :class="[
              'shrink-0 w-12 h-12 rounded-2xl flex items-center justify-center shadow-sm border transition-all',
              isViewMode ? 'bg-amber-50 border-amber-100 text-amber-600' : 'bg-blue-50 border-blue-100 text-blue-600'
            ]">
              <i :class="[isViewMode ? 'fa-solid fa-eye' : 'fa-solid fa-feather-pointed', 'text-xl']"></i>
            </div>
            <div>
              <h3 class="text-xl font-bold text-gray-900 tracking-tight">{{ modalTitle }}</h3>
              <p class="text-sm text-gray-500">Configure priority levels and visual identity</p>
            </div>
          </div>
          <button @click="$emit('close')" class="group p-2 hover:bg-red-50 rounded-full transition-all">
            <i class="fa-solid fa-xmark text-gray-400 group-hover:text-red-500"></i>
          </button>
        </div>

        <div class="px-8 py-8 overflow-y-auto max-h-[70vh] custom-scrollbar">
          <div class="grid grid-cols-1 md:grid-cols-6 gap-x-6 gap-y-8">
            
            <div class="md:col-span-4 space-y-2">
              <label class="text-sm font-bold text-gray-700 ml-1">Priority Name <span v-if="!isViewMode" class="text-red-400">*</span></label>
              <input 
                type="text" 
                v-model="formData.name" 
                :disabled="isViewMode" 
                class="w-full px-4 py-3 bg-gray-50/50 border border-gray-200 rounded-2xl text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/5 focus:border-blue-500 transition-all outline-none disabled:opacity-60 disabled:cursor-not-allowed"
                placeholder="e.g. High Priority"
              >
            </div>

            <div class="md:col-span-2 space-y-2">
              <label class="text-sm font-bold text-gray-700 ml-1">Weight</label>
              <input 
                type="number" 
                v-model="formData.weight" 
                :disabled="isViewMode" 
                class="w-full px-4 py-3 bg-gray-50/50 border border-gray-200 rounded-2xl text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/5 focus:border-blue-500 transition-all outline-none text-center font-mono"
              >
            </div>

           
            <div class="md:col-span-6 space-y-2">
              <label class="text-sm font-bold text-gray-700 ml-1">Icon Class</label>
              <div class="relative">
                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none text-gray-400">
                  <i :class="formData.icon || 'fa-solid fa-tag'"></i>
                </div>
                <input 
                  type="text" 
                  v-model="formData.icon" 
                  :disabled="isViewMode" 
                  class="w-full px-4 py-3 bg-gray-50/50 border border-gray-200 rounded-2xl text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/5 focus:border-blue-500 transition-all outline-none pl-11" 
                  placeholder="fa-solid fa-fire"
                >
              </div>
            </div>

            <div class="md:col-span-6 space-y-2">
              <label class="text-sm font-bold text-gray-700 ml-1">Description</label>
              <textarea 
                v-model="formData.description" 
                :disabled="isViewMode" 
                rows="3" 
                class="w-full px-4 py-3 bg-gray-50/50 border border-gray-200 rounded-2xl text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/5 focus:border-blue-500 transition-all outline-none resize-none disabled:opacity-60" 
                placeholder="Notes about this priority level..."
              ></textarea>
            </div>
          </div>
        </div>

        <div class="px-8 py-6 bg-white border-t border-gray-50 flex justify-end gap-3">
          <button 
            @click="$emit('close')" 
            class="px-6 py-3 bg-white text-gray-600 text-sm font-bold rounded-2xl border border-gray-200 hover:bg-gray-50 active:scale-[0.97] transition-all"
          >
            {{ isViewMode ? 'Dismiss' : 'Cancel' }}
          </button>
          <button 
            v-if="!isViewMode" 
            @click="$emit('save')" 
            class="px-8 py-3 bg-slate-900 text-white text-sm font-bold rounded-2xl hover:bg-blue-600 hover:shadow-lg hover:shadow-blue-200 active:scale-[0.97] transition-all flex items-center gap-2"
          >
            <i class="fa-solid fa-check-double text-xs"></i>
            {{ isEditMode ? 'Update Priority' : 'Save Priority' }}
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
  formData: {
    type: Object,
    default: () => ({
       name: '',
       weight: 0,
       icon: '',
       description: '',
       Titlemsg: ''
    })
  },
  errors: Object,
});

defineEmits(['close', 'save']);

const isViewMode = computed(() => props.formData.Titlemsg === 'view');
const isEditMode = computed(() => props.formData.Titlemsg === 'edit');

const modalTitle = computed(() => {
  if (isViewMode.value) return 'Priority Details';
  if (isEditMode.value) return 'Edit Priority';
  return 'New Priority';
});
</script>

<style scoped>
/* ส่วนนี้ใช้ CSS มาตรฐาน ไม่ต้องใช้ @apply */
.modal-fade-enter-active, .modal-fade-leave-active { 
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1); 
}
.modal-fade-enter-from, .modal-fade-leave-to { 
  opacity: 0; 
  transform: scale(0.95) translateY(10px); 
}

.custom-scrollbar::-webkit-scrollbar { width: 5px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { 
  background-color: #e2e8f0; 
  border-radius: 99px; 
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover { 
  background-color: #cbd5e1; 
}
</style>