<template>
    <div class="flex-1 overflow-auto p-4 md:p-8 bg-gradient-to-br from-gray-50 to-gray-100 min-h-screen">
        <div class="max-w-7xl mx-auto space-y-6">
            <!-- Header Card -->
            <div class="bg-white p-6 md:p-8 rounded-2xl shadow-lg border border-gray-100">
                <div class="flex items-center justify-between mb-6">
                    <div>
                        <h2 class="text-2xl md:text-3xl font-bold text-gray-900 flex items-center gap-3">
                            <span class="w-2 h-8 bg-gradient-to-b from-blue-500 to-blue-600 rounded-full"></span>
                            รายงานตามช่วงเวลา
                        </h2>
                        <p class="text-gray-500 mt-1 text-sm">ค้นหาข้อมูลตามวันที่ที่ต้องการ</p>
                    </div>
                    <div class="hidden md:flex items-center gap-2 px-4 py-2 bg-blue-50 rounded-lg">
                        <i class="fa-solid fa-calendar-range text-blue-600"></i>
                        <span class="text-sm font-medium text-blue-700">Date Range</span>
                    </div>
                </div>

                <!-- Search Form -->
                <form class="flex flex-col md:flex-row gap-4 items-end">
                    <div class="flex-1 md:flex-initial">
                        <label class="block text-sm font-semibold text-gray-700 mb-2 flex items-center gap-2">
                            <i class="fa-solid fa-calendar-day text-gray-400 text-xs"></i>
                            ตั้งแต่วันที่
                        </label>
                        <input 
                            type="date" 
                            v-model="filters.startDate"
                            class="border-2 border-gray-200 rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500 w-full md:w-52 bg-white transition-all hover:border-gray-300"
                        >
                    </div>
                    
                    <div class="flex-1 md:flex-initial">
                        <label class="block text-sm font-semibold text-gray-700 mb-2 flex items-center gap-2">
                            <i class="fa-solid fa-calendar-check text-gray-400 text-xs"></i>
                            ถึงวันที่
                        </label>
                        <input 
                            type="date" 
                            v-model="filters.endDate"
                            class="border-2 border-gray-200 rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500 w-full md:w-52 bg-white transition-all hover:border-gray-300"
                        >
                    </div>
                    
                    <button 
                        type="button" 
                        @click="fetchSearch" 
                        :disabled="isloading"
                        class="bg-gradient-to-r from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800 text-white px-8 py-3 rounded-xl text-sm font-semibold transition-all shadow-md hover:shadow-lg disabled:opacity-50 disabled:cursor-not-allowed transform hover:-translate-y-0.5 active:translate-y-0"
                    >
                        <i :class="isloading ? 'fa-solid fa-spinner animate-spin' : 'fa-solid fa-magnifying-glass'" class="mr-2"></i>
                        {{ isloading ? 'กำลังค้นหา...' : 'ค้นหา' }}
                    </button>
                    
                    <button 
                        type="button" 
                        @click="exportExcel" 
                        v-if="searchResult.length > 0"
                        class="bg-gradient-to-r from-green-600 to-green-700 hover:from-green-700 hover:to-green-800 text-white px-8 py-3 rounded-xl text-sm font-semibold shadow-md hover:shadow-lg transition-all md:ml-auto transform hover:-translate-y-0.5 active:translate-y-0"
                    >
                        <i class="fa-solid fa-file-excel mr-2"></i>
                        Export Excel
                    </button>
                </form>
            </div>

            <!-- Stats Summary (if data exists) -->
            <div v-if="searchResult.length > 0" class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <!-- Total Tickets -->
                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">ทั้งหมด</p>
                            <p class="text-2xl font-bold text-gray-900 mt-1">{{ searchResult.length }}</p>
                            <p class="text-xs text-gray-500 mt-1">รายการ</p>
                        </div>
                        <div class="w-12 h-12 bg-blue-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-ticket text-blue-600 text-xl animate-bounce"></i>
                        </div>
                    </div>
                </div>

                <!-- Resolved Tickets -->
                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">แก้ไขแล้ว</p>
                            <p class="text-2xl font-bold text-green-600 mt-1">{{ resolvedCount }}</p>
                            <p class="text-xs text-gray-500 mt-1">{{ resolvedPercentage }}%</p>
                        </div>
                        <div class="w-12 h-12 bg-green-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-circle-check text-green-600 text-xl animate-bounce"></i>
                        </div>
                    </div>
                </div>

                <!-- Pending Tickets -->
                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">กำลังดำเนินการ</p>
                            <p class="text-2xl font-bold text-orange-600 mt-1">{{ pendingCount }}</p>
                            <p class="text-xs text-gray-500 mt-1">{{ pendingPercentage }}%</p>
                        </div>
                        <div class="w-12 h-12 bg-orange-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-hourglass-half text-orange-600 text-xl animate-bounce"></i>
                        </div>
                    </div>
                </div>

                <!-- Closed Tickets -->
                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">ปิดงานแล้ว</p>
                            <p class="text-2xl font-bold text-purple-600 mt-1">{{ closedCount }}</p>
                            <p class="text-xs text-gray-500 mt-1">{{ closedPercentage }}%</p>
                        </div>
                        <div class="w-12 h-12 bg-purple-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-check-double text-purple-600 text-xl animate-bounce"></i>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Results Header -->
            <div class="bg-white rounded-2xl shadow-lg border border-gray-100 overflow-hidden">
                <div class="px-6 py-5 border-b border-gray-200 bg-gradient-to-r from-gray-50 to-white flex flex-col md:flex-row justify-between items-start md:items-center gap-3">
                    <div>
                        <h3 class="font-bold text-gray-900 text-lg flex items-center gap-2">
                            <i class="fa-solid fa-table text-gray-600"></i>
                            ผลการค้นหา
                        </h3>
                        <p class="text-sm text-gray-500 mt-1">
                            <i class="fa-solid fa-calendar text-xs mr-1"></i>
                            <span class="font-semibold text-blue-600">{{ formatDateShort(filters.startDate) }}</span>
                            <i class="fa-solid fa-arrow-right text-xs mx-2 text-gray-400"></i>
                            <span class="font-semibold text-blue-600">{{ formatDateShort(filters.endDate) }}</span>
                            <span class="text-gray-400 ml-2">({{ daysDiff }} วัน)</span>
                        </p>
                    </div>
                    <div class="flex items-center gap-2">
                        <span class="px-4 py-2 rounded-xl bg-gradient-to-r from-blue-100 to-blue-50 text-blue-700 font-bold text-sm shadow-sm">
                            <i class="fa-solid fa-list-check mr-1.5"></i>
                            {{ searchResult.length }} รายการ
                        </span>
                    </div>
                </div>

                <!-- Table Component -->
                <Report_Date_Range_Table  
                    :items="searchResult"
                    :isLoading="isloading"
                    :columns="columns"
                />
            </div>

            <!-- Pagination -->
            <Pagination 
                v-if="pagination.totalPages > 1 && !isloading" 
                :pagination="pagination"
                :totalPagesArray="totalPagesArray" 
                @changePage="changePage" 
            />
            <div v-else-if="searchResult.length > 0 && !isloading" class="text-center py-4 text-sm text-gray-600 bg-white rounded-xl shadow-sm border border-gray-100">
                <i class="fa-solid fa-check-circle text-green-500 mr-2"></i>
                แสดง {{ pagination.totalRecords }} รายการ
            </div>
        </div>
    </div>
</template>

<script setup>
import { onMounted, computed } from 'vue';
import { GetReportSearch } from '@/composables/reports/getReportSearch';
import Report_Date_Range_Table from '@/components/admin/reports/Report_Date_Range_Table.vue';
import Pagination from '@/components/admin/users/Pagination.vue';
import dayjs from 'dayjs';

const { 
    isloading,
    filters,
    searchResult,
    pagination,
    totalPagesArray,
    fetchSearch,
    exportExcel,
    resetPageAndFetch,
    changePage,
} = GetReportSearch();

const columns = [
    { key: 'created_at', label: 'วันที่แจ้ง' },
    { key: 'id', label: 'Ticket ID' },
    { key: 'title', label: 'หัวข้อปัญหา' },
    { key: 'user_name', label: 'ผู้แจ้ง' },
    { key: 'status_name', label: 'สถานะ' },
    { key: 'assignee_name', label: 'ผู้รับผิดชอบ' }
];

// Calculate days difference
const daysDiff = computed(() => {
   if (!filters.value.startDate || !filters.value.endDate) return
   const start = dayjs(filters.value.startDate);
    const end = dayjs(filters.value.endDate);
    console.log(start)
    console.log(end)
    return end.diff(start, 'day') + 1;
});

// Count Resolved tickets
const resolvedCount = computed(() => {
    return searchResult.value.filter(item => 
        item.status_name?.toLowerCase() === 'resolved' || 
        item.status_name?.toLowerCase().includes('แก้ไข')
    ).length;
});

// Count Pending/In Progress tickets
const pendingCount = computed(() => {
    return searchResult.value.filter(item => {
        const status = item.status_name?.toLowerCase() || '';

        const pendingKeywords = [
            'progress', 'pending', 'open', 'in progress', 
            'กำลัง', 'รอ', 'เปิด', 'ดำเนินการ'
        ];
      return pendingKeywords.some(keyword => status.includes(keyword));
    }).length;
});

// Count Closed tickets
const closedCount = computed(() => {
    return searchResult.value.filter(item => 
        item.status_name?.toLowerCase() === 'closed' || 
        item.status_name?.toLowerCase().includes('ปิด')
    ).length;
});

// Calculate percentages
const resolvedPercentage = computed(() => {
    if (searchResult.value.length === 0) return 0;
    return Math.round((resolvedCount.value / searchResult.value.length) * 100);
});

const pendingPercentage = computed(() => {
    if (searchResult.value.length === 0) return 0;
    return Math.round((pendingCount.value / searchResult.value.length) * 100);
});

const closedPercentage = computed(() => {
    if (searchResult.value.length === 0) return 0;
    return Math.round((closedCount.value / searchResult.value.length) * 100);
});

// Format date for display
const formatDateShort = (date) => {
    if (!date) return '-';
    return dayjs(date).format('DD MMM YYYY');
};

onMounted(() => {
    fetchSearch(1);
});
</script>