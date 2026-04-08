<template>
    <div>
        <div class="flex-1 overflow-auto p-8">
            <div class="max-w-7xl mx-auto">
                
                <div class="flex justify-between items-center mb-6">
                    <div>
                        <h2 class="text-2xl font-bold text-gray-900">Users</h2>
                        <p class="text-sm text-gray-500 mt-1">จัดการข้อมูลสมาชิก</p>
                    </div>
                    <button @click="handleAddUser"
                        class=" cursor-pointer bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center justify-center gap-2 transition">
                        <i class="fa-solid fa-plus"></i> Add User
                    </button>
                </div>

                <!-- 
                    /* Props (ส่งข้อมูลจากแม่ไปลูก) */
                    /* 1. ส่ง filters ปัจจุบัน ผสมกับค่า limit (จำนวนต่อหน้า) ไปให้ลูกแสดงผล */
                    /* 2. ส่ง Array ข้อมูลแผนกไปให้ลูก เพื่อเอาไปวนลูปสร้าง Dropdown List */
                    /* Events (รับค่าจากลูกส่งกลับมาแม่) */
                    /* 3. เมื่อมีการพิมพ์ในช่อง Search -> เรียกฟังก์ชัน handleSearchUpdate */
                    /* 4. เมื่อมีการเลือก Role ใหม่ -> เรียกฟังก์ชัน handleRoleUpdate */
                    /* 5. เมื่อมีการเลือกแผนกใหม่ -> เรียกฟังก์ชัน handleDepartmentUpdate */
                    /* 6. เมื่อมีการเปลี่ยนจำนวนรายการต่อหน้า (Limit) -> เรียกฟังก์ชัน handleLimitUpdate */
                -->
                <!-- <UserFilters 
                    :filters="{ ...filters, limit: pagination.limit }"
                    :departments="departments" 
                    @update:search="handleSearchUpdate"
                    @update:role="handleRoleUpdate"
                    @update:department_id="handleDepartmentUpdate"
                    @update:limit="handleLimitUpdate"
                /> -->

                <UserFilters 
                    :filters="filters"
                    :departments="departments" 
                    @update:search="handleSearchUpdate"
                    @update:role="handleRoleUpdate"
                    @update:department_id="handleDepartmentUpdate"
                    @update:limit="handleLimitUpdate"
                    @update:status="handleStatusUpdate" 
                />

                

                <UserTable 
                    :users="users"
                    :isLoading="isLoading"
                    @view="handleViewUser"
                    @edit="handleEditUser"
                    @delete="handleDeleteUser"
                    @restore="handleRestore"
                />

                <Pagination 
                    v-if="pagination.totalPages > 1 && !isLoading"
                    :pagination="pagination"
                    :totalPagesArray="totalPagesArray"
                    @change-page="changePage"
                />
                
                <div v-else-if="users.length > 0 && !isLoading" class="mt-6 text-sm text-gray-600">
                    Showing {{ pagination.totalRecords }} result(s).
                </div>
            </div>
        </div>

        <UserModal 
            :isOpen="isUserModalOpen"
            :formData="formData"
            :departments="departments"
            :showPassword="isPasswordVisible"
            :errors="errors"
            @close="closeUserModal"
            @save="saveUser"
            @togglePassword="togglePasswordVisibility"
        />
    </div>
</template>

<script setup>
import {  onMounted } from 'vue';

// Import Composables (Logic ที่ถูกแยกออกไปเพื่อความสะอาดของโค้ด)
import { useUsers } from '@/composables/users/useUsers';
import { useUserForm } from '@/composables/users/useUserForm';
import { useDepartments } from '@/composables/users/useDepartments';

// Import Child Components
import UserFilters from '@/components/admin/users/UserFilters.vue';
import UserTable from '@/components/admin/users/UserTable.vue';
import UserModal from '@/components/admin/users/UserModal.vue';
import Pagination from '@/components/admin/users/Pagination.vue';


// --- 1. Use Users Composable ---
// จัดการ State ของรายการผู้ใช้, การโหลด, การกรอง และการแบ่งหน้า
const {
    users,
    isLoading,
    filters,
    pagination,
    totalPagesArray,
    fetchUsers,       // ฟังก์ชันดึงข้อมูล API
    debounceSearch,   // ฟังก์ชันหน่วงเวลาค้นหา
    resetPageAndFetch,// รีเซ็ตหน้ากลับไปหน้า 1 แล้วดึงข้อมูลใหม่
    changePage,       // เปลี่ยนหน้า
    handleSaveUser,
    deleteUser   ,     // ลบผู้ใช้
    handleRestoreUser
} = useUsers();

// --- 2. Use Form Composable ---
// จัดการ State ของฟอร์ม Modal, การเปิดปิด, และ Validation
const {
    formData,
    isUserModalOpen,
    isPasswordVisible,
    errors,
    openUserModal,
    closeUserModal,
    togglePasswordVisibility,
} = useUserForm();

// --- 3. Use Departments Composable ---
// จัดการข้อมูลแผนกสำหรับนำไปแสดงใน Dropdown
const { departments, fetchDepartments } = useDepartments();

// --- Event Handlers (ฟังก์ชันจัดการเหตุการณ์ต่างๆ) ---

// เมื่อมีการพิมพ์ค้นหา
const handleSearchUpdate = (value) => {
    filters.value.search = value;
    debounceSearch(); // ใช้ debounce เพื่อไม่ให้ยิง API ถี่เกินไป
};

// เมื่อเลือก Role
const handleRoleUpdate = (value) => {
    filters.value.role = value;
    resetPageAndFetch(); // เปลี่ยนเงื่อนไขต้องกลับไปหน้า 1
};

const handleStatusUpdate = (value) => {
    filters.value.is_active = value;
    resetPageAndFetch(); // เปลี่ยนเงื่อนไขต้องกลับไปหน้า 1
};

// เมื่อเลือกแผนก
const handleDepartmentUpdate = (value) => {
    filters.value.department_id = value;
    resetPageAndFetch();
};

// เมื่อเปลี่ยนจำนวนรายการต่อหน้า (Limit)
const handleLimitUpdate = (value) => {
    pagination.value.limit = parseInt(value);
    resetPageAndFetch();
};

// กดปุ่ม Add User (เปิด Modal ว่างๆ)
const handleAddUser = () => {
    openUserModal(); // เรียกใช้โดยไม่ส่ง data = เป็นการ Reset form
};

// กดปุ่ม View (ดวงตา)
const handleViewUser = (userId) => {
    const user = users.value.find(u => u.ID === userId);
    if (user) {
        // map ข้อมูลจากตารางเข้าสู่ Form State พร้อมระบุโหมด 'view'
        openUserModal({
            ID: user.ID,
            Name: user.Name,
            Email: user.Email,
            Role: user.Role,
            DepartmentID: user.Department?.ID || '',
            Titlemsg: 'view' // flag บอก Modal ว่าเป็นโหมดดูอย่างเดียว
        });
    }
};

// กดปุ่ม Edit (ดินสอ)
const handleEditUser = (userId) => {
    const user = users.value.find(u => u.ID === userId);
    if (user) {
        // map ข้อมูลเข้า Form พร้อมระบุโหมด 'edit'
        openUserModal({
            ID: user.ID,
            Name: user.Name,
            Email: user.Email,
            Role: user.Role,
            DepartmentID: user.Department?.ID || '',
            Titlemsg: 'edit'
        });
    }
};

// กดปุ่ม Delete
const handleDeleteUser = (userId, userName) => {
    deleteUser(userId, userName); // เรียก Logic ลบจาก Composable
};

// ฟังก์ชันบันทึกข้อมูล (ใช้ร่วมกันทั้ง Create และ Update)
const saveUser = async () => {
    await handleSaveUser(formData.value, closeUserModal);
};

const handleRestore = async(userId) => {
    // Logic การกู้คืนผู้ใช้
    console.log("Restore user with ID:", userId);
    await handleRestoreUser(userId);
};

// --- Lifecycle Hooks ---
onMounted(() => {
    // ดึงข้อมูล User และ แผนก ทันทีที่หน้าเว็บโหลดเสร็จ
    fetchUsers();
    fetchDepartments();
});
</script>