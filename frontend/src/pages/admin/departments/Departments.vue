<template>
    <div class="flex-1 overflow-auto p-8">
        <div class="max-w-5xl mx-auto">

            <div class="flex justify-between items-center mb-6">
                <div>
                    <h2 class="text-2xl font-bold text-gray-900">Departments</h2>
                    <p class="text-sm text-gray-500 mt-1">จัดการข้อมูลแผนกภายในองค์กร</p>
                </div>
                 <button @click="handleAddDep"
                    class="bg-blue-600 cursor-pointer hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center justify-center gap-2 transition">
                    <i class="fa-solid fa-plus"></i>New Department
                </button>
               
            </div>

            <!-- table -->
            <DepartmentTable :columns="tableColumns" :items="departments" :is-loading="isLoading" @edit="handleEditDep" @delete="handleDeleteDep" />
            <Pagination v-if="pagination.totalPages > 1 && !isLoading" :pagination="pagination"
                :totalPagesArray="totalPagesArray" @change-page="changePage" />
            <div v-else-if="departments.length > 0 && !isLoading" class="mt-6 text-sm text-gray-600">
                Showing {{ pagination.totalRecords }} result(s).
            </div>
        </div>


        <DepartmentModal :isOpen="isDepModalOpen" :formData="formData" :errors="errors" @close="closeDepModal"  @save="saveDep" />
    </div>
    
</template>

<script setup>
import { onMounted } from 'vue';

import { useDepartment } from '@/composables/departments/useDepartment';
import { useDepartmentForm } from '@/composables/departments/useDepartmentForm';
 // Import Child Components
import DepartmentTable from '@/components/admin/departments/DepartmentTable.vue';
import Pagination from '@/components/admin/users/Pagination.vue';
import DepartmentModal from '@/components/admin/departments/DepartmentModal.vue';



const {
    departments,
    fetchDepartments,
    isLoading,
    pagination,
    totalPagesArray,
    resetPageAndFetch,
    HandleSave,
    DeleteDep,
    changePage,
} = useDepartment();
const {
    formData,
    isDepModalOpen,
    errors,
    openDepModal,
    closeDepModal,
} = useDepartmentForm()

const tableColumns = [
    { key: 'ID', label: 'ID' },
    { key: 'Name', label: 'Department Name' },
    { key: 'Description', label: 'Description' },
];
const handleAddDep = () => {
    openDepModal()
}

const handleEditDep = (depId) => {
    try{
       const dep = departments.value.find(d => d.ID === depId)
       if(dep) {
            openDepModal({
                ID:dep.ID,
                name:dep.Name,
                description:dep.Description,
                Titlemsg: 'edit'
            })
        }
    }catch(error) {
        console.log(`OPEN Dialog False ${error}`)
    }
};  

const handleDeleteDep = async(depId, depName) => {
   DeleteDep(depId, depName);
};

const saveDep = async() => {
   await HandleSave(formData.value, closeDepModal);
}
// -- Lifecycle Hooks --
onMounted(() => {
    fetchDepartments()
})
</script>