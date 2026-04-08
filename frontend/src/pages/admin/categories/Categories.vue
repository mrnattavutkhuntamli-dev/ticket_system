<template>
    <div class="flex-1 overflow-auto p-8">
        <div class="max-w-5xl mx-auto">

            <div class="flex justify-between items-center mb-6">
                <div>
                    <h2 class="text-2xl font-bold text-gray-900">Ticket Categories</h2>
                    <p class="text-sm text-gray-500 mt-1">กำหนดหมวดหมู่ของปัญหาเพื่อการจัดกลุ่ม Ticket</p>
                </div>

                <button @click="handleAddCats"
                    class="bg-blue-600 cursor-pointer hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center justify-center gap-2 transition">
                    <i class="fa-solid fa-plus"></i>New Category
                </button>
            </div>

            <CatTable :cats="categories" :is-loading="isLoading" @edit="handleEditCat" @delete="handleDeleteCat" />
            <Pagination v-if="pagination.totalPages > 1 && !isLoading" :pagination="pagination"
                :totalPagesArray="totalPagesArray" @change-page="changePage" />
            <div v-else-if="categories.length > 0 && !isLoading" class="mt-6 text-sm text-gray-600">
                Showing {{ pagination.totalRecords }} result(s).
            </div>
        </div>



        <CatModal
          :isOpen="isCatModalOpen"
          :formData="formData"
          :errors="errors"
          @close="closeCatModal"
          @save="saveCat"
        />

    </div>
</template>

<script setup>
import { onMounted } from 'vue';
// Import Composables (Logic ที่ถูกแยกออกไปเพื่อความสะอาดของโค้ด)
import { useCategories } from '@/composables/categories/useCategories'
import { useCatForm } from '@/composables/categories/useCatForm';
//Import Child Components
import CatTable from '@/components/admin/categories/CatTable.vue';
import Pagination from '@/components/admin/users/Pagination.vue';
import CatModal from '@/components/admin/categories/CatModal.vue';

// ตั้งค่า Base URL และ Headers สำหรับ API
const {
    isLoading,
    categories,
    totalPagesArray,
    pagination,
    fetcCats, // ฟังก์ชันดึงข้อมูล API
    changePage,
    saveCats,
    deleteCats,
} = useCategories();

const {
    formData,
    isCatModalOpen,
    errors,
    openCatModal,
    closeCatModal,
} = useCatForm()

const handleAddCats = () => {
    openCatModal();
}
const handleEditCat = (catId) => {
    const cat = categories.value.find(c => c.ID === catId)
    if (cat) {
       openCatModal({
         ID:cat.ID,
         name:cat.Name,
         description:cat.Description,
         Titlemsg: 'edit'
       })
    }
}

const handleDeleteCat = (catId) => {
    const cat = categories.value.find(c => c.ID === catId)
    if (cat) {
        deleteCats(cat.ID, cat.Name)
    }
}

const saveCat = async() => {
   const save = await saveCats(formData.value,closeCatModal);
}

// -- Lifecycle Hooks --
onMounted(() => {
    fetcCats()
})
</script>