<template>
  <Transition name="modal-scale">
    <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center p-4 overflow-y-auto" role="dialog" aria-modal="true">
      <div class="fixed inset-0 bg-slate-900/60 backdrop-blur-sm transition-opacity" @click="$emit('close')"></div>
      
      <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-3xl z-10 transform transition-all overflow-hidden flex flex-col border border-gray-100">
        
        <div class="px-8 py-6 border-b border-gray-50 flex items-center justify-between">
          <div class="flex items-center gap-4">
            <div class="shrink-0 w-12 h-12 rounded-2xl bg-blue-50 flex items-center justify-center shadow-inner">
              <i class="fa-solid fa-user-gear text-blue-600 text-xl"></i>
            </div>
            <div>
              <h3 class="text-xl font-bold text-gray-900 tracking-tight">{{ modalTitle }}</h3>
              <p class="text-sm text-gray-500 font-medium">จัดการข้อมูลและสิทธิ์การเข้าใช้งาน</p>
            </div>
          </div>
          <button @click="$emit('close')" class="p-2 rounded-full hover:bg-gray-100 text-gray-400 hover:text-gray-600 transition-colors">
            <i class="fa-solid fa-xmark text-lg"></i>
          </button>
        </div>

        <div class="px-8 py-8 overflow-y-auto max-h-[70vh]">
          <div class="space-y-6">
            
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div class="space-y-2">
                <label class="text-sm font-semibold text-gray-700 ml-1">Full Name <span class="text-red-500">*</span></label>
                <div class="relative group">
                  <div class="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-gray-400 group-focus-within:text-blue-500 transition-colors">
                    <i class="fa-solid fa-id-card text-sm"></i>
                  </div>
                  <input 
                    type="text" 
                    v-model="formData.name"
                    :disabled="isViewMode"
                    class="w-full pl-10 pr-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all disabled:bg-gray-100/70"
                    placeholder="Somchai Jaidee"
                  >
                </div>
              </div>

              <div class="space-y-2">
                <label class="text-sm font-semibold text-gray-700 ml-1">Email Address <span class="text-red-500">*</span></label>
                <div class="relative group">
                  <div class="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-gray-400 group-focus-within:text-blue-500 transition-colors">
                    <i class="fa-solid fa-envelope text-sm"></i>
                  </div>
                  <input 
                    type="email" 
                    v-model="formData.email"
                    :disabled="isViewMode"
                    class="w-full pl-10 pr-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all disabled:bg-gray-100/70"
                    placeholder="somchai@company.com"
                  >
                </div>
              </div>
            </div>

            <div class="space-y-2">
              <label class="text-sm font-semibold text-gray-700 ml-1">
                Password <span v-if="!isEditMode && !isViewMode" class="text-red-500">*</span>
              </label>
              <div class="relative group">
                <div class="absolute inset-y-0 left-0 pl-3.5 flex items-center pointer-events-none text-gray-400 group-focus-within:text-blue-500 transition-colors">
                  <i class="fa-solid fa-lock text-sm"></i>
                </div>
                <input 
                  :type="showPassword ? 'text' : 'password'"
                  v-model="formData.password"
                  :disabled="isViewMode"
                  :placeholder="isEditMode ? 'Leave blank to keep current' : '••••••••'"
                  class="block w-full pl-10 pr-11 py-2.5 bg-gray-50 border rounded-xl text-sm transition-all focus:outline-none focus:ring-4 focus:ring-blue-500/10 disabled:bg-gray-100/70"
                  :class="passwordFieldClass"
                >
                <button 
                  v-if="!isViewMode"
                  type="button" 
                  @click="$emit('togglePassword')"
                  class="absolute inset-y-0 right-0 pr-3.5 flex items-center text-gray-400 hover:text-blue-600 transition-colors"
                >
                  <i class="fa-solid" :class="showPassword ? 'fa-eye-slash' : 'fa-eye'"></i>
                </button>
              </div>
              <p v-if="isEditMode && !isViewMode" class="text-[11px] text-gray-400 ml-1 italic">* เว้นว่างไว้หากไม่ต้องการเปลี่ยนรหัสผ่าน</p>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div class="space-y-2">
                <label class="text-sm font-semibold text-gray-700 ml-1">Role <span class="text-red-500">*</span></label>
                <div class="relative">
                  <select 
                    v-model="formData.role"
                    :disabled="isViewMode"
                    class="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all appearance-none disabled:bg-gray-100/70"
                  >
                    <option value="">Select Role</option>
                    <option value="user">User</option>
                    <option value="admin">Admin</option>
                    <option value="officer">Officer</option>
                  </select>
                  <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none text-gray-400">
                    <i class="fa-solid fa-chevron-down text-[10px]"></i>
                  </div>
                </div>
              </div>

              <div class="space-y-2">
                <label class="text-sm font-semibold text-gray-700 ml-1">Department <span class="text-red-500">*</span></label>
                <div class="relative">
                  <select 
                    v-model="formData.DepartmentID"
                    :disabled="isViewMode"
                    class="w-full px-4 py-2.5 bg-gray-50 border border-gray-200 rounded-xl text-sm focus:bg-white focus:ring-4 focus:ring-blue-500/10 focus:border-blue-500 outline-none transition-all appearance-none disabled:bg-gray-100/70"
                  >
                    <option value="">All Departments</option>
                    <option v-for="dept in departments" :key="dept.ID" :value="dept.ID">
                      {{ dept.Name }}
                    </option>
                  </select>
                  <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none text-gray-400">
                    <i class="fa-solid fa-chevron-down text-[10px]"></i>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="px-8 py-5 bg-gray-50 border-t border-gray-100 flex justify-end gap-3">
          <button 
            type="button" 
            @click="$emit('close')"
            class="px-5 py-2.5 text-sm font-bold text-gray-600 bg-white border border-gray-200 rounded-xl hover:bg-gray-100 transition-all active:scale-95 shadow-sm"
          >
            Cancel
          </button>
          
          <button 
            v-if="!isViewMode"
            type="button" 
            @click="$emit('save')"
            class="px-6 py-2.5 text-sm font-bold text-white bg-blue-600 rounded-xl hover:bg-blue-700 shadow-lg shadow-blue-500/20 transition-all active:scale-95 flex items-center gap-2"
          >
            <i class="fa-solid fa-circle-check"></i>
            {{ isEditMode ? 'Update User' : 'Create Account' }}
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
    departments: Array,
    showPassword: Boolean,
    errors: Object
});

defineEmits(['close', 'save', 'togglePassword']);

const isViewMode = computed(() => props.formData.Titlemsg === 'view');
const isEditMode = computed(() => props.formData.Titlemsg === 'edit');

const modalTitle = computed(() => {
    if (isViewMode.value) return 'User Information';
    if (isEditMode.value) return 'Update Profile';
    return 'New User Account';
});

const passwordFieldClass = computed(() => {
    return props.errors?.password 
        ? 'border-red-500 focus:ring-red-500/10 focus:border-red-500 bg-red-50/30'
        : 'border-gray-200 focus:border-blue-500 focus:ring-blue-500/10';
});
</script>

<style scoped>
.modal-scale-enter-active,
.modal-scale-leave-active {
  transition: all 0.25s ease-out;
}

.modal-scale-enter-from {
  opacity: 0;
  transform: scale(0.95) translateY(-10px);
}

.modal-scale-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(10px);
}

/* Custom Select Arrow Styling */
select {
  background-image: none;
}
</style>