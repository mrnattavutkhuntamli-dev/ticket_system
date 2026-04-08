<template>
    <div class="flex-1 overflow-auto p-4 md:p-8 bg-gradient-to-br from-gray-50 to-gray-100 min-h-screen">
        <div class="max-w-7xl mx-auto space-y-6">
            <!-- Header Section -->
            <div class="bg-white p-6 md:p-8 rounded-2xl shadow-lg border border-gray-100">
                <div class="flex items-center justify-between mb-6">
                    <div>
                        <h2 class="text-2xl md:text-3xl font-bold text-gray-900 flex items-center gap-3">
                            <span class="w-2 h-8 bg-gradient-to-b from-blue-500 to-blue-600 rounded-full"></span>
                            รายงานการแจ้งซ่อม
                        </h2>
                        <p class="text-gray-500 mt-1 text-sm">ภาพรวมข้อมูลประจำปี</p>
                    </div>
                    <div class="hidden md:flex items-center gap-2 px-4 py-2 bg-blue-50 rounded-lg">
                        <i class="fa-solid fa-calendar-days text-blue-600"></i>
                        <span class="text-sm font-medium text-blue-700">{{ filters.Year }}</span>
                    </div>
                </div>

                <div class="flex flex-col md:flex-row gap-4 items-end">
                    <div class="flex-1 md:flex-initial">
                        <label class="block text-sm font-semibold text-gray-700 mb-2">
                            <i class="fa-solid fa-calendar text-gray-400 mr-1"></i>
                            เลือกปีงบประมาณ
                        </label>
                        <select 
                            v-model="filters.Year" 
                            class="border-2 border-gray-200 rounded-xl px-4 py-3 text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500 w-full md:w-56 bg-white transition-all hover:border-gray-300"
                        >
                            <option v-for="y in yearOptions" :key="y" :value="y">ปี {{ y }}</option>
                        </select>
                    </div>
                    <button 
                        type="button" 
                        @click="fetchReportYear" 
                        :disabled="isloading" 
                        class="bg-gradient-to-r from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800 text-white px-8 py-3 rounded-xl text-sm font-semibold transition-all shadow-md hover:shadow-lg disabled:opacity-50 disabled:cursor-not-allowed transform hover:-translate-y-0.5 active:translate-y-0"
                    >
                        <i :class="isloading ? 'fa-solid fa-spinner animate-spin' : 'fa-solid fa-chart-line'" class="mr-2"></i>
                        {{ isloading ? 'กำลังประมวลผล...' : 'ประมวลผล' }}
                    </button>
                </div>
            </div>

            <!-- Stats Cards -->
            <div v-if="summaryData" class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">ทั้งหมด</p>
                            <p class="text-2xl font-bold text-gray-900 mt-1">{{ summaryData.total_tickets }}</p>
                        </div>
                        <div class="w-12 h-12 bg-blue-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-ticket text-blue-600 text-xl"></i>
                        </div>
                    </div>
                </div>

                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">แก้ไขแล้ว</p>
                            <p class="text-2xl font-bold text-green-600 mt-1">{{ summaryData.resolved }}</p>
                        </div>
                        <div class="w-12 h-12 bg-green-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-circle-check text-green-600 text-xl"></i>
                        </div>
                    </div>
                </div>

                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">ค้างจ่าย</p>
                            <p class="text-2xl font-bold text-orange-600 mt-1">{{ summaryData.pending }}</p>
                        </div>
                        <div class="w-12 h-12 bg-orange-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-clock text-orange-600 text-xl"></i>
                        </div>
                    </div>
                </div>

                <div class="bg-white p-5 rounded-xl shadow-md border border-gray-100 hover:shadow-lg transition-shadow">
                    <div class="flex items-center justify-between">
                        <div>
                            <p class="text-xs font-medium text-gray-500 uppercase tracking-wide">เวลาเฉลี่ย</p>
                            <p class="text-2xl font-bold text-blue-600 mt-1">{{ summaryData.avg_time_all_year }}</p>
                        </div>
                        <div class="w-12 h-12 bg-blue-100 rounded-xl flex items-center justify-center">
                            <i class="fa-solid fa-hourglass-half text-blue-600 text-xl"></i>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Table Section -->
            <div class="bg-white rounded-2xl shadow-lg border border-gray-100 overflow-hidden">
                <div class="px-6 py-5 border-b border-gray-200 bg-gradient-to-r from-gray-50 to-white">
                    <h3 class="font-bold text-gray-900 text-lg flex items-center gap-2">
                        <i class="fa-solid fa-table text-gray-600"></i>
                        ข้อมูลรายเดือน
                    </h3>
                </div>
                
                <div class="overflow-x-auto">
                    <table class="w-full text-left border-collapse">
                        <thead class="bg-gradient-to-r from-gray-50 to-gray-100 border-b-2 border-gray-200">
                            <tr class="text-xs font-bold text-gray-600 uppercase tracking-wider">
                                <th class="px-6 py-4 whitespace-nowrap">
                                    <i class="fa-solid fa-calendar-days mr-2 text-gray-400"></i>เดือน
                                </th>
                                <th class="px-4 py-4 text-center whitespace-nowrap">ทั้งหมด</th>
                                <th class="px-4 py-4 text-center whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1">
                                        <span class="w-2 h-2 bg-blue-500 rounded-full"></span>
                                        เปิดใหม่
                                    </span>
                                </th>
                                <th class="px-4 py-4 text-center whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1">
                                        <span class="w-2 h-2 bg-yellow-500 rounded-full"></span>
                                        กำลังทำ
                                    </span>
                                </th>
                                <th class="px-4 py-4 text-center whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1">
                                        <span class="w-2 h-2 bg-green-500 rounded-full"></span>
                                        แก้ไขแล้ว
                                    </span>
                                </th>
                                <th class="px-4 py-4 text-center whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1">
                                        <span class="w-2 h-2 bg-gray-500 rounded-full"></span>
                                        ปิดงาน
                                    </span>
                                </th>
                                <th class="px-4 py-4 text-center whitespace-nowrap">
                                    <span class="inline-flex items-center gap-1">
                                        <span class="w-2 h-2 bg-red-500 rounded-full"></span>
                                        รอ
                                    </span>
                                </th>
                                <th class="px-4 py-4 text-center whitespace-nowrap bg-orange-50">
                                    <span class="inline-flex items-center gap-1">
                                        <span class="w-2 h-2 bg-orange-500 rounded-full"></span>
                                        ค้างจ่าย
                                    </span>
                                </th>
                                <th class="px-6 py-4 text-right whitespace-nowrap">เวลาเฉลี่ย (ชม.)</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-100">
                            <tr v-if="isloading">
                                <td colspan="9" class="px-6 py-16 text-center">
                                    <div class="flex flex-col items-center gap-3">
                                        <i class="fa-solid fa-spinner animate-spin text-3xl text-blue-500"></i>
                                        <p class="text-gray-400 font-medium">กำลังโหลดข้อมูล...</p>
                                    </div>
                                </td>
                            </tr>
                            <tr 
                                v-for="item in reportData" 
                                :key="item.month_index" 
                                class="hover:bg-blue-50/50 transition-colors group"
                            >
                                <td class="px-6 py-4 font-semibold text-gray-900 whitespace-nowrap">
                                    {{ item.month_name }}
                                </td>
                                <td class="px-6 py-4 text-center font-medium text-gray-900">
                                    {{ item.total_tickets }}
                                </td>
                                <td class="px-4 py-4 text-center">
                                    <span class="inline-flex items-center justify-center min-w-[2rem] px-2 py-1 bg-blue-100 text-blue-700 rounded-lg font-medium text-sm">
                                        {{ item.open }}
                                    </span>
                                </td>
                                <td class="px-4 py-4 text-center">
                                    <span class="inline-flex items-center justify-center min-w-[2rem] px-2 py-1 bg-yellow-100 text-yellow-700 rounded-lg font-medium text-sm">
                                        {{ item.in_progress }}
                                    </span>
                                </td>
                                <td class="px-4 py-4 text-center">
                                    <span class="inline-flex items-center justify-center min-w-[2rem] px-2 py-1 bg-green-100 text-green-700 rounded-lg font-medium text-sm">
                                        {{ item.resolved }}
                                    </span>
                                </td>
                                <td class="px-4 py-4 text-center">
                                    <span class="inline-flex items-center justify-center min-w-[2rem] px-2 py-1 bg-gray-100 text-gray-700 rounded-lg font-medium text-sm">
                                        {{ item.closed }}
                                    </span>
                                </td>
                                <td class="px-4 py-4 text-center">
                                    <span class="inline-flex items-center justify-center min-w-[2rem] px-2 py-1 bg-red-100 text-red-700 rounded-lg font-medium text-sm">
                                        {{ item.on_hold }}
                                    </span>
                                </td>
                                <td class="px-4 py-4 text-center bg-orange-50/50">
                                    <span class="inline-flex items-center justify-center min-w-[2rem] px-2 py-1 bg-orange-100 text-orange-700 rounded-lg font-bold text-sm">
                                        {{ item.pending }}
                                    </span>
                                </td>
                                <td class="px-6 py-4 text-right text-gray-600 font-medium whitespace-nowrap">
                                    <i class="fa-solid fa-clock text-xs text-gray-400 mr-1"></i>
                                    {{ item.avg_time }}
                                </td>
                            </tr>
                        </tbody>
                        
                        <tfoot v-if="summaryData" class="bg-gradient-to-r from-slate-50 to-slate-100 border-t-2 border-gray-300">
                            <tr class="font-bold text-sm">
                                <td class="px-6 py-5 text-gray-900 uppercase tracking-wide">
                                    <i class="fa-solid fa-chart-pie mr-2 text-gray-600"></i>
                                    รวมทั้งปี
                                </td>
                                <td class="px-6 py-5 text-center text-gray-900 text-lg">
                                    {{ summaryData.total_tickets }}
                                </td>
                                <td colspan="3" class="px-6 py-5 text-center">
                                    <span class="inline-flex items-center gap-2 px-4 py-2 bg-green-100 text-green-700 rounded-lg">
                                        <i class="fa-solid fa-check-circle"></i>
                                        <span>แก้ไข: {{ summaryData.resolved }}</span>
                                    </span>
                                </td>
                                <td colspan="2" class="px-6 py-5 text-center">
                                    <span class="inline-flex items-center gap-2 px-4 py-2 bg-orange-100 text-orange-700 rounded-lg">
                                        <i class="fa-solid fa-exclamation-circle"></i>
                                        <span>ค้างจ่าย: {{ summaryData.pending }}</span>
                                    </span>
                                </td>
                                <td colspan="2" class="px-6 py-5 text-right">
                                    <span class="inline-flex items-center gap-2 px-4 py-2 bg-blue-100 text-blue-700 rounded-lg">
                                        <i class="fa-solid fa-hourglass-half"></i>
                                        <span>{{ summaryData.avg_time_all_year }} ชม.</span>
                                    </span>
                                </td>
                            </tr>
                        </tfoot>
                    </table>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { onMounted } from 'vue';
import { GetReportYear } from '@/composables/reports/getReportYear';

const { isloading, filters, reportData, summaryData, yearOptions, fetchReportYear } = GetReportYear();

onMounted(async () => {
    await fetchReportYear();
});
</script>