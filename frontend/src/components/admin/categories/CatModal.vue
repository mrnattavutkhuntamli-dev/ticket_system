<template>
  <Transition name="fade">
    <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4 overflow-hidden" role="dialog" aria-modal="true">
      <div class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm transition-opacity" @click="$emit('close')"></div>

      <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-2xl z-10 transform transition-all flex flex-col border border-gray-100">
        
        <div class="px-6 py-5 border-b border-gray-100 flex items-center justify-between">
          <div class="flex items-center gap-4">
            <div :class="[
              'w-11 h-11 rounded-xl flex items-center justify-center transition-all shadow-sm',
              isViewMode ? 'bg-indigo-50 text-indigo-600' : 'bg-blue-50 text-blue-600'
            ]">
              <i :class="[isViewMode ? 'fa-solid fa-eye' : 'fa-solid fa-folder-plus', 'text-lg']"></i>
            </div>
            <div>
              <h3 class="text-lg font-bold text-gray-900 leading-none">{{ modalTitle }}</h3>
              <p class="text-xs text-gray-500 mt-1.5 uppercase tracking-wider font-medium">Category Management</p>
            </div>
          </div>
          <button @click="$emit('close')" class="text-gray-400 hover:text-gray-600 hover:bg-gray-100 p-2 rounded-full transition-all">
            <i class="fa-solid fa-xmark"></i>
          </button>
        </div>

        <div class="p-8">
          <div class="space-y-5">
            <div>
              <label class="block text-sm font-semibold text-gray-700 mb-1.5">
                Category Name <span v-if="!isViewMode" class="text-red-500">*</span>
              </label>
              <div class="relative group">
                <input 
                  type="text"
                  v-model="formData.name"
                  :disabled="isViewMode"
                  class="w-full border border-gray-200 rounded-xl py-2.5 px-4 bg-gray-50/50 text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 transition-all outline-none disabled:bg-gray-100 disabled:text-gray-500"
                  placeholder="e.g. Hardware, Software, Services"
                >
              </div>
            </div>

            <div>
              <label class="block text-sm font-semibold text-gray-700 mb-1.5">Description</label>
              <textarea
                v-model="formData.description"
                :disabled="isViewMode"
                rows="4"
                class="w-full border border-gray-200 rounded-xl py-2.5 px-4 bg-gray-50/50 text-gray-900 focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 transition-all outline-none resize-none disabled:bg-gray-100"
                placeholder="Describe this category purpose..."
              ></textarea>
            </div>
          </div>
        </div>

        <div class="px-6 py-4 bg-gray-50/50 border-t border-gray-100 flex justify-end gap-3 rounded-b-2xl">
          <button 
            type="button" 
            @click="$emit('close')"
            class="px-5 py-2 text-sm font-semibold text-gray-600 bg-white border border-gray-300 rounded-xl hover:bg-gray-50 hover:border-gray-400 transition-all active:scale-95 shadow-sm"
          >
            Cancel
          </button>

          <button 
            v-if="!isViewMode" 
            type="button" 
            @click="$emit('save')"
            class="px-6 py-2 text-sm font-semibold text-white bg-blue-600 rounded-xl hover:bg-blue-700 hover:shadow-lg hover:shadow-blue-500/20 transition-all active:scale-95 flex items-center gap-2"
          >
            <i class="fa-solid fa-check text-xs"></i>
            {{ isEditMode ? 'Save Changes' : 'Create Category' }}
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
    if (isViewMode.value) return 'View Category';
    if (isEditMode.value) return 'Edit Category';
    return 'Add New Category';
});
</script>

<style scoped>
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}
.fade-enter-from, .fade-leave-to {
  opacity: 0;
  transform: scale(0.98);
}
</style>