<template>
     <div class="flex-1 overflow-auto p-8">
            <div class="max-w-5xl mx-auto">
                
                <div class="flex justify-between items-center mb-6">
                    <div>
                        <h2 class="text-2xl font-bold text-gray-900">Ticket Priorities</h2>
                        <p class="text-sm text-gray-500 mt-1">กำหนดระดับความเร่งด่วนและน้ำหนัก (Weight) สำหรับจัดเรียงงาน</p>
                    </div>
                    <button @click="openModalPriority" 
                        class=" cursor-pointer bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center gap-2 transition">
                        <i class="fa-solid fa-plus"></i> New Priority
                    </button>
                </div>
                <PrioritiesTable
                    :priorities="priorities"
                    :isLoading="isLoading"
                    @toggle="handleToggle"
                    @edit="handleEditPriority"
                    @delete="handleDeletePriority"
                />
                 <Pagination v-if="pagination.totalPages > 1 && !isLoading" :pagination="pagination"
                :totalPagesArray="totalPagesArray" @change-page="changePage" />
                <div v-else-if="priorities.length > 0 && !isLoading" class="mt-6 text-sm text-gray-600">
                    Showing {{ pagination.totalRecords }} result(s).
                </div>
            </div>
        </div>
        <PrioritiesModal 
            :isOpen="isPrioritiesModalOpen" 
            :formData="formData" 
            :errors="errors" 
            @close="closePrioritiesModal"  
            @save="handleAddPriority" />
</template>

<script setup>
import { onMounted } from 'vue';
import { usePriorities } from '@/composables/priorities/usePriorites';
import { usePrioritesForm } from '@/composables/priorities/usePrioritesForm';
import PrioritiesTable from '@/components/admin/priorities/PrioritiesTable.vue';
import Pagination from '@/components/admin/users/Pagination.vue';
import PrioritiesModal from '@/components/admin/priorities/PrioritiesModal.vue';

const {
        priorities,
        isLoading,  
        pagination,
        totalPagesArray,
        fetchPriorities,
        changePage,
        handleSavePriority,
        handlehandleToggle,
        deletePriority
} = usePriorities();


const {
    isPrioritiesModalOpen,
    formData,
    errors,
    openPrioritiesModal,
    closePrioritiesModal,
    resetForm
}= usePrioritesForm();

const  openModalPriority = () => {
    resetForm();
    openPrioritiesModal();
}

const handleToggle = (item) => {
    // หา Object ใน priorities ที่มี ID ตรงกับที่ส่งมา แล้วสลับค่า Boolean
    const index = priorities.value.findIndex(p => p.ID === item.ID);
    if (index !== -1) {
        priorities.value[index].CanBeReopened = !priorities.value[index].CanBeReopened;
        // console.log(`ID: ${item.ID} เปลี่ยนเป็น: ${priorities.value[index].CanBeReopened}`);
        handlehandleToggle(priorities.value[index]);
    }
}
const handleEditPriority = (priority) => {  
    try{
        const prt = priorities.value.find(p => p.ID === priority.ID);
        if(prt) {
            console.log(prt)
            openPrioritiesModal({
                ID: prt.ID,
                name: prt.Name,
                description: prt.Description,
                weight: prt.Weight,
                icon: prt.Icon,
                bg_color: prt.BgColor,
                text_color: prt.TextColor
            });
        }
    }catch(error){
        console.error('Error editing priority:', error);
    }
}
const handleDeletePriority = async(priorityId, priorityName) => {
    await deletePriority(priorityId, priorityName);

}

const handleAddPriority = async() => {
    await handleSavePriority(formData.value, closePrioritiesModal);
}

onMounted(() => {
    fetchPriorities();
});
</script>