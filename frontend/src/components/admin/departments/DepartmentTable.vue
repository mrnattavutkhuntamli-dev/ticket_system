<template>
      <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
                <table class="w-full text-left">
                    <thead class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-gray-500 uppercase">
                        <tr>
                            <th v-for="col in columns" :key="col.key" class="px-6 py-4">{{ col.label }}</th>
                            <th class="px-6 py-4 text-right w-32">Action</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        <tr  v-if="isLoading"  class="text-center">
                            <td :colspan="columns.length+1" class="px-6 py-4 text-gray-500 font-mono text-xs">
                                <i class="fa-solid fa-spinner fa-spin mr-2"></i> กำลังโหลดข้อมูล...
                            </td>
                        </tr>
                        <tr v-else-if="items.length ===0" class="text-center">
                            <td :colspan="columns.length+1" class="px-6 py-4 text-gray-500">ไม่พบข้อมูล</td>
                        </tr>
                        <!-- <tr v-for="deps in items" class="hover:bg-gray-50 transition">
                            <td class="px-6 py-4 text-gray-500 font-mono text-xs">#{{ deps.ID }}</td>
                            <td class="px-6 py-4 font-medium text-gray-900">{{ deps.Name }}</td>
                            <td class="px-6 py-4 text-sm text-gray-600">{{ deps.Description != "" ? deps.Description :"-"   }}</td>
                            <td class="px-6 py-4 text-right space-x-2">
                                <button @click="$emit('edit',deps.ID)" class="text-gray-400 cursor-pointer hover:text-blue-600"><i
                                        class="fa-solid fa-pen"></i></button>
                                <button @click="$emit('delete',deps.ID, deps.Name)" class="text-gray-400 cursor-pointer hover:text-red-600"><i
                                        class="fa-solid fa-trash"></i></button>
                            </td>
                        </tr> -->
                        <!-- // v-for items  -->
                        <tr v-else v-for="item in items" :key="item.ID" class="hover:bg-gray-50 transition">
                            <td v-for="col in columns" :key="col.key" :class="['px-6 py-4', col.tdClass]">
                                <template v-if="col.key === 'ID'">
                                <span class="text-gray-500 font-mono text-xs">#{{ item[col.key] }}</span>
                                </template>
                                <template v-else-if="col.key === 'Description'">
                                <span class="text-sm text-gray-600">{{ item[col.key] || '-' }}</span>
                                </template>
                                <template v-else>
                                {{ item[col.key] }}
                                </template>
                            </td>

                            <td class="px-6 py-4 text-right space-x-2">
                                <button @click="$emit('edit', item.ID)" class="text-gray-400 cursor-pointer hover:text-blue-600">
                                    <i class="fa-solid fa-pen"></i>
                                </button>
                                <button @click="$emit('delete', item.ID, item.Name)" class="text-gray-400 cursor-pointer hover:text-red-600">
                                    <i class="fa-solid fa-trash"></i>
                                </button>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
</template>

<script setup>
defineProps({
    columns:{
        type:Array,
        required:true,
    },
    items: Array,
    isLoading: Boolean
});

defineEmits(['view', 'edit', 'delete']);

</script>