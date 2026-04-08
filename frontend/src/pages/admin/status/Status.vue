<template>
  <div class="flex-1 overflow-auto p-8">
    <div class="max-w-5xl mx-auto">
        <div class="flex justify-between items-center mb-6">
            <div>
                <h2 class="text-2xl font-bold text-gray-900">Status</h2>
                <p class="text-sm text-gray-500 mt-1">จัดการข้อมูลสถานะการซ่อม</p>
            </div>
              <button  @click="handleAddStatus"
                class="bg-blue-600 cursor-pointer hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center justify-center gap-2 transition">
                <i class="fa-solid fa-plus"></i>New Status
            </button>
        </div>


        <StatusTable :statuses="statuses" :is-loading="isLoading" @toggle="handleToggle"  
              @edit="handleEditStatus"
              @delete="handleDeleteStatus" />
        <Pagination v-if="pagination.totalPages > 1 && !isLoading" :pagination="pagination"
                :totalPagesArray="totalPagesArray" @change-page="changePage" />
        <div v-else-if="statuses.length > 0 && !isLoading" class="mt-6 text-sm text-gray-600">
            Showing {{ pagination.totalRecords }} result(s).
        </div>
    </div>

    <StatusModal  :isOpen="isStatusModalOpen" :formData="formData" :errors="errors"  @close="closeStatusModal"  @save="saveStatus" />
  </div>
</template>

<script setup> 
  import { onMounted } from 'vue';
  // Import Composables (Logic ที่ถูกแยกออกไปเพื่อความสะอาดของโค้ด)
  import { useStatus } from '@/composables/status/useStatus'
  import { useStatusForm } from '@/composables/status/useStatusForm'
  //Import Child Components
  import StatusTable from '@/components/admin/status/StatusTable.vue';
  import Pagination from '@/components/admin/users/Pagination.vue';
  import StatusModal from '@/components/admin/status/StatusModal.vue';


  // ตั้งค่า Base URL และ Headers สำหรับ API
  const {
    statuses,
    isLoading,
    pagination,
    totalPagesArray,
    fetchStatuses,
    changePage,
    handleSave,
    handlehandleToggle,
    deleteStatus
  } = useStatus();

  const {
    isStatusModalOpen,
    formData,
    errors,
    openStatusModal,
    closeStatusModal,
    resetForm
  } = useStatusForm();
  
  const handleToggle = (item) => {
    // หา Object ใน statuses ที่มี ID ตรงกับที่ส่งมา แล้วสลับค่า Boolean
    const index = statuses.value.findIndex(s => s.ID === item.ID);
    if (index !== -1) {
      statuses.value[index].CanBeReopened = !statuses.value[index].CanBeReopened;
      
      // ตรงนี้คุณสามารถเพิ่มการเรียก API ได้ เช่น:
      // await api.updateStatus(item.ID, statuses.value[index].CanBeReopened);
      // console.log(`ID: ${item.ID} เปลี่ยนเป็น: ${statuses.value[index].CanBeReopened}`);
      handlehandleToggle(statuses.value[index]);
    }
  };

  const handleAddStatus = () => {
    resetForm();
    openStatusModal();
  };


  const handleEditStatus = (status) => {
    try{
      const stat = statuses.value.find(s => s.ID === status.ID)
      if(stat) {
          openStatusModal({
              ID:stat.ID,
              name:stat.Name,
              Icon:stat.Icon,
              Colorstatus:stat.Colorstatus,
              description:stat.Description,
              SystemCode:stat.SystemCode,
              canBeReopened: stat.CanBeReopened,
              Titlemsg: 'edit'
          })
        }
      } catch(error) {
          console.log(`OPEN Dialog False ${error}`)
    }
  };

  
  const handleDeleteStatus = (statusId, statusName) => {
    deleteStatus(statusId, statusName);
  };

  const saveStatus = async() => {
    // Logic สำหรับการบันทึกสถานะ
    await handleSave(formData.value, closeStatusModal);
  };


  onMounted(() => {
      fetchStatuses()
  })
</script>