<template>
    <div class="flex flex-col gap-4 mb-6">
        <div class="flex space-x-1 bg-white p-1 rounded-lg border border-gray-200 shadow-sm mb-6 w-fit">
            <button 
                v-for="status in statusOptions" 
                :key="status.value"
                type="button"
                @click="$emit('update:status', status.value)"
                :class="[
                    ' cursor-pointer px-4 py-1.5 text-sm font-medium rounded-md transition-all duration-200',
                    filters.is_active === status.value 
                        ? 'text-blue-700 bg-blue-50 shadow-sm' 
                        : 'text-gray-500 hover:text-gray-700 hover:bg-gray-50'
                ]"
            >
                {{ status.label }}
            </button>
        </div>

        <div class="flex flex-col md:flex-row gap-4 md:items-center">
            <div class="relative w-full md:w-64">
                <input 
                    type="text" 
                    placeholder="Search users..." 
                    :value="filters.search"
                    @input="$emit('update:search', $event.target.value)"
                    class="w-full pl-9 pr-4 py-2 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-blue-500"
                >
                <i class="fa-solid fa-magnifying-glass absolute left-3 top-2.5 text-gray-400 text-xs"></i>
            </div>

            <select 
                :value="filters.role" 
                @change="$emit('update:role', $event.target.value)"
                class="cursor-pointer border-gray-300 border rounded-lg px-3 py-2 text-sm bg-white md:w-40 w-full"
            >
                <option value="">All Roles</option>
                <option value="admin">Admin</option>
                <option value="officer">Officer</option>
                <option value="user">User</option>
            </select>

            <select 
                :value="filters.department_id" 
                @change="$emit('update:department_id', $event.target.value)"
                class="cursor-pointer border-gray-300 border rounded-lg px-3 py-2 text-sm bg-white md:w-48 w-full"
            >
                <option value="">All Departments</option>
                <option v-for="dept in departments" :key="dept.ID" :value="dept.ID">
                    {{ dept.Name }}
                </option>
            </select>

            <select 
                :value="filters.limit" 
                @change="$emit('update:limit', Number($event.target.value))"
                class="cursor-pointer border-gray-300 border rounded-lg px-3 py-2 text-sm bg-white md:w-32 w-full"
            >
                <option :value="10">10 / page</option>
                <option :value="25">25 / page</option>
                <option :value="50">50 / page</option>
            </select>
        </div>
    </div>
</template>

<script setup>
const props = defineProps({
    filters: {
        type: Object,
        default: () => ({ status: '', search: '', role: '', department_id: '', limit: 10 })
    },
    departments: Array
});

defineEmits(['update:search', 'update:role', 'update:department_id', 'update:limit', 'update:status']);

const statusOptions = [
    { label: 'All', value: '' },
    { label: 'Is Active', value: 'true' },
    { label: 'Is Inactive', value: 'false' }
];
</script>