<template>
    <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
            <thead class="bg-gradient-to-r from-gray-50 to-gray-100 border-b-2 border-gray-200">
                <tr class="text-xs font-bold text-gray-600 uppercase tracking-wider">
                    <th 
                        v-for="col in columns"
                        :key="col.key"
                        :class="['px-6 py-4 whitespace-nowrap', col.tdClass]"
                    >
                        <div class="flex items-center gap-2">
                            <i 
                                v-if="getColumnIcon(col.key)" 
                                :class="[getColumnIcon(col.key), 'text-gray-400 text-xs']"
                            ></i>
                            {{ col.label }}
                        </div>
                    </th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
                <!-- Loading State -->
                <tr v-if="isLoading">
                    <td
                        :colspan="columns.length"
                        class="px-6 py-16 text-center"
                    >
                        <div class="flex flex-col items-center gap-3">
                            <i class="fa-solid fa-spinner animate-spin text-3xl text-blue-500"></i>
                            <p class="text-gray-400 font-medium">กำลังโหลดข้อมูล...</p>
                        </div>
                    </td>
                </tr>

                <!-- Empty State -->
                <tr v-else-if="items.length === 0">
                    <td
                        :colspan="columns.length"
                        class="px-6 py-16 text-center"
                    >
                        <div class="flex flex-col items-center gap-3">
                            <div class="w-16 h-16 bg-gray-100 rounded-full flex items-center justify-center">
                                <i class="fa-solid fa-inbox text-2xl text-gray-400"></i>
                            </div>
                            <div>
                                <p class="text-gray-600 font-medium">ไม่พบข้อมูล</p>
                                <p class="text-gray-400 text-sm mt-1">ไม่มีรายการในช่วงเวลาที่เลือก</p>
                            </div>
                        </div>
                    </td>
                </tr>

                <!-- Data Rows -->
                <tr
                    v-else
                    v-for="item in items"
                    :key="item.id"
                    class="hover:bg-blue-50/50 transition-colors group"
                >
                    <td
                        v-for="col in columns"
                        :key="col.key"
                        :class="['px-6 py-4 text-sm', col.tdClass]"
                    >
                        <!-- Date Columns -->
                        <template v-if="col.key === 'created_at' || col.key === 'closed_at'">
                            <div class="flex items-center gap-2 text-gray-600">
                                <i class="fa-solid fa-calendar-clock text-xs text-gray-400"></i>
                                <span class="font-medium">
                                    {{ item[col.key] ? formatDate(item[col.key]) : "-" }}
                                </span>
                            </div>
                        </template>

                        <!-- ID Column -->
                        <template v-else-if="col.key === 'id'">
                            <div class="flex items-center gap-2">
                                <div class="w-8 h-8 bg-blue-100 rounded-lg flex items-center justify-center">
                                    <i class="fa-solid fa-hashtag text-blue-600 text-xs"></i>
                                </div>
                                <span class="font-mono font-bold text-blue-600">
                                    {{ item[col.key] }}
                                </span>
                            </div>
                        </template>

                        <!-- Title Column -->
                        <template v-else-if="col.key === 'title'">
                            <div class="max-w-md">
                                <p class="font-semibold text-gray-900 truncate group-hover:text-blue-600 transition-colors">
                                    {{ item[col.key] }}
                                </p>
                            </div>
                        </template>

                        <!-- Status Column -->
                        <template v-else-if="col.key === 'status_name'">
                            <span
                                :style="{
                                    color: item.status_color,
                                    backgroundColor: item.status_color + '15',
                                    borderColor: item.status_color + '30',
                                }"
                                class="px-3 py-1.5 rounded-lg text-xs font-bold inline-flex items-center border shadow-sm"
                            >
                                <i :class="[item.status_icon, 'mr-2 text-sm']"></i>
                                {{ item.status_name }}
                            </span>
                        </template>

                        <!-- User Names -->
                        <template v-else-if="col.key === 'user_name' || col.key === 'assignee_name'">
                            <div v-if="item[col.key]" class="flex items-center gap-2">
                                <div class="w-8 h-8 bg-gradient-to-br from-purple-500 to-blue-500 rounded-lg flex items-center justify-center text-white font-bold text-xs shadow-sm">
                                    {{ item[col.key].charAt(0).toUpperCase() }}
                                </div>
                                <span class="font-medium text-gray-700">{{ item[col.key] }}</span>
                            </div>
                            <span v-else class="text-gray-400 italic">-</span>
                        </template>

                        <!-- Default -->
                        <template v-else>
                            <span class="text-gray-700">{{ item[col.key] || "-" }}</span>
                        </template>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

<script setup>
import dayjs from "dayjs";

defineProps({
    items: {
        type: Array,
        required: true,
        default: () => [],
    },
    columns: {
        type: Array,
        required: true,
    },
    isLoading: {
        type: Boolean,
        default: false,
    },
});

// Format date
const formatDate = (dateStr) => {
    if (!dateStr) return "-";
    return dayjs(dateStr).format("DD/MM/YYYY HH:mm");
};

// Get icon for column header
const getColumnIcon = (key) => {
    const icons = {
        'created_at': 'fa-solid fa-calendar-plus',
        'closed_at': 'fa-solid fa-calendar-check',
        'id': 'fa-solid fa-hashtag',
        'title': 'fa-solid fa-file-lines',
        'user_name': 'fa-solid fa-user',
        'status_name': 'fa-solid fa-signal',
        'assignee_name': 'fa-solid fa-user-gear',
    };
    return icons[key] || null;
};
</script>