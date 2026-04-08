<template>
    <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-x-auto">
        <table class="min-w-full text-left border-collapse">
            <thead class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-gray-500 uppercase font-mono">
                <tr>
                    <th class="px-6 py-4 italic">User Info</th>
                    <th class="px-6 py-4">Role</th>
                    <th class="px-6 py-4">Department</th>
                    <th class="px-6 py-4 text-center">Status</th>
                    <th class="px-6 py-4 whitespace-nowrap">Created At</th>
                    <th class="px-6 py-4 text-right">Actions</th>
                </tr>
            </thead>

            <tbody class="divide-y divide-gray-100 text-sm">
                <tr v-if="isLoading" class="text-center">
                    <td colspan="6" class="px-6 py-10 text-gray-500">
                        <i class="fa-solid fa-spinner fa-spin mr-2"></i> กำลังโหลดข้อมูล...
                    </td>
                </tr>

                <tr v-else-if="users.length === 0" class="text-center">
                    <td colspan="6" class="px-6 py-10 text-gray-400 italic font-light">
                        ไม่พบข้อมูลในฐานข้อมูล
                    </td>
                </tr>

                <tr v-for="user in users" :key="user.ID" 
                    class="hover:bg-gray-50/80 transition-all duration-200"
                    :class="{'bg-red-50/40': user.DeletedAt}" 
                >
                    <td class="px-6 py-4">
                        <div class="flex items-center gap-3">
                            <div class="w-10 h-10 rounded-full bg-indigo-100 text-indigo-600 flex items-center justify-center font-bold text-xs ring-2 ring-white">
                                {{ getUserInitials(user.Name) }}
                            </div>
                            <div>
                                <div class="font-semibold text-gray-800">{{ user.Name }}</div>
                                <div class="text-xs text-gray-400">{{ user.Email }}</div>
                            </div>
                        </div>
                    </td>
                    <td class="px-6 py-4">
                        <UserRoleBadge :role="user.Role" />
                    </td>
                    <td class="px-6 py-4 text-gray-500 font-medium">
                        {{ user.Department?.Name || '—' }}
                    </td>
                    <td class="px-6 py-4 text-center">
                        <div v-if="user.DeletedAt" class="inline-flex items-center px-2 py-0.5 rounded-md text-[10px] font-bold bg-red-100 text-red-600 border border-red-200 uppercase tracking-tighter">
                            Deleted
                        </div>
                        <UserStatusBadge v-else :isActive="user.is_active" />
                    </td>
                    <td class="px-6 py-4 text-gray-400 text-xs">
                        {{ getTimeSinceCreation(user.CreatedAt) }}
                    </td>

                    <td class="px-6 py-4 text-right whitespace-nowrap">
                        <div class="flex justify-end gap-1.5">
                            <template v-if="!user.DeletedAt">
                                <button @click="$emit('view', user.ID)" class="p-2 cursor-pointer text-gray-400 hover:text-blue-500 hover:bg-blue-50 rounded-lg transition" title="ดูรายละเอียด">
                                    <i class="fa-solid fa-eye text-sm"></i>
                                </button>
                                
                                <button 
                                    :disabled="getSessionID() === user.ID" 
                                    @click="$emit('edit', user.ID)" 
                                    class="p-2 transition-all rounded-lg cursor-pointer"
                                    :class="getSessionID() !== user.ID 
                                        ? 'text-gray-400 hover:text-amber-500 hover:bg-amber-50' 
                                        : 'text-gray-200 cursor-not-allowed'" 
                                >
                                    <i :class="getSessionID() !== user.ID ? 'fa-solid fa-pen-to-square' : 'fa-solid fa-lock text-xs'"></i>
                                </button>

                                <button 
                                    :disabled="getSessionID() === user.ID || user.Role === 'admin'" 
                                    @click="$emit('delete', user.ID, user.Name)" 
                                    class="p-2 transition-all rounded-lg cursor-pointer"
                                    :class="(getSessionID() !== user.ID && user.Role !== 'admin')
                                        ? 'text-gray-400 hover:text-red-500 hover:bg-red-50' 
                                        : 'text-gray-200 cursor-not-allowed'"
                                    :title="getSessionID() === user.ID ? 'ลบตัวเองไม่ได้' : (user.Role === 'admin' ? 'ลบ Admin ไม่ได้' : 'ลบผู้ใช้')"
                                >
                                    <i v-if="getSessionID() === user.ID || user.Role === 'admin'" class="fa-solid fa-shield-halved text-xs"></i>
                                    <i v-else class="fa-solid fa-trash-can"></i>
                                </button>
                            </template>

                            <template v-else>
                                <button 
                                    @click="$emit('restore', user.ID, user.Name)" 
                                    class="group flex items-center gap-2 px-3 py-1.5 text-xs font-bold text-emerald-600 bg-emerald-50 hover:bg-emerald-600 hover:text-white rounded-lg border border-emerald-200 transition-all duration-300 shadow-sm"
                                >
                                    <i class="fa-solid fa-rotate-left group-hover:-rotate-45 transition-transform"></i> Restore
                                </button>
                            </template>
                        </div>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

<script setup>
import UserRoleBadge from './UserRoleBadge.vue';
import UserStatusBadge from './UserStatusBadge.vue';
import { useUsers } from '@/composables/users/useUsers';

const { getTimeSinceCreation } = useUsers();

const props = defineProps({
    users: { type: Array, default: () => [] },
    isLoading: { type: Boolean, default: false }
});

defineEmits(['view', 'edit', 'delete', 'restore']);

const getSessionID = () => {
    const user = sessionStorage.getItem('userLogin');
    if (!user) return null;
    try {
        return JSON.parse(user).user_id;
    } catch (e) {
        return null;
    }
}

const getUserInitials = (name) => {
    return name ? name.trim().split(' ').map(n => n[0]).join('').toUpperCase() : 'U';
};
</script>