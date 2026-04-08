<!-- src/components/admin/UserTable.vue -->
<template>
    <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-x-auto">
        <table class="min-w-full text-left border-collapse">
            <thead class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-gray-500 uppercase">
                <tr>
                    <th class="px-6 py-4">Category Name</th>
                    <th class="px-6 py-4">Description</th>
                    <th class="px-6 py-4 text-right">Actions</th>
                </tr>
            </thead>

            <tbody class="divide-y divide-gray-100 text-sm">
                <tr v-if="isLoading" class="text-center">
                    <td colspan="5" class="px-6 py-10 text-gray-500">
                        <i class="fa-solid fa-spinner fa-spin mr-2"></i> กำลังโหลดข้อมูลหมวดหมู่...
                    </td>
                </tr>

                <tr v-else-if="cats.length === 0" class="text-center">
                    <td colspan="5" class="px-6 py-10 text-gray-500">ไม่พบข้อมูลผู้ใช้งาน</td>
                </tr>

                <tr v-for="cat in cats" :key="cat.ID" class="hover:bg-gray-50 transition">
                    <td class="px-6 py-4">
                        <div class="flex items-center gap-3">
                            <div class="w-10 h-10 rounded-full bg-blue-100 text-blue-600 flex items-center justify-center font-bold text-xs">
                                {{ getUserInitials(cat.Name) }}
                            </div>
                            
                            <div>
                                <div class="font-medium text-gray-900">{{ cat.Name }}</div>
                            </div>
                        </div>
                    </td>
                    <td>
                        <div>
                            <div class="font-medium text-gray-900">{{ cat.Description }}</div>
                        </div>
                    </td>
                    <td class="px-6 py-4 text-right space-x-2">
                        <button @click="$emit('edit', cat.ID)" class="text-gray-400 hover:text-amber-500 cursor-pointer" title="Edit">
                            <i class="fa-solid fa-pen"></i>
                        </button>
                        <button @click="$emit('delete', cat.ID, cat.Name)" class="text-gray-400 hover:text-red-600 cursor-pointer " title="Delete">
                            <i class="fa-solid fa-trash"></i>
                        </button>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

<script setup>
// import UserRoleBadge from './UserRoleBadge.vue';
// import UserStatusBadge from './UserStatusBadge.vue';

defineProps({
    cats: Array,
    isLoading: Boolean
});

defineEmits(['view', 'edit', 'delete']);

const getUserInitials = (name) => {
    return name ? name.split(' ').map(n => n[0]).join('') : 'U';
};
</script>