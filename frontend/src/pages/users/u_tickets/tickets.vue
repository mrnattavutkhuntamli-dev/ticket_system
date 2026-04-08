<template>
    <div class="min-h-screen bg-gradient-to-br from-gray-50 to-gray-100">
        <div class="flex-1 overflow-auto p-4 sm:p-6 lg:p-8">
            <div class="max-w-7xl mx-auto">
                <!-- Header Section -->
                <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6 mb-6">
                    <div class="flex flex-col lg:flex-row justify-between items-start lg:items-center gap-4">
                        <div class="flex items-center gap-4">
                            <div class="w-12 h-12 bg-gradient-to-br from-blue-500 to-blue-600 rounded-xl flex items-center justify-center shadow-lg shadow-blue-500/30">
                                <i class="fa-solid fa-ticket text-white text-xl"></i>
                            </div>
                            <div>
                                <h2 class="text-2xl font-bold text-gray-900 tracking-tight">Tickets Management</h2>
                                <p class="text-sm text-gray-500 mt-0.5 flex items-center gap-2">
                                    <i class="fa-solid fa-list-check text-xs"></i>
                                    รายการแจ้งซ่อมทั้งหมด
                                </p>
                            </div>
                        </div>

                        <div class="flex flex-col sm:flex-row gap-3 w-full lg:w-auto">
                            <!-- Search Input -->
                            <div class="relative group">
                                <input 
                                    type="text" 
                                    v-model="filters.search" 
                                    placeholder="ค้นหาตั๋ว..." 
                                    @input="fetchTickets"
                                    class="w-full sm:w-72 pl-11 pr-4 py-2.5 border border-gray-200 rounded-xl text-sm focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none transition-all duration-200 group-hover:border-gray-300 bg-gray-50 focus:bg-white">
                                <i class="fa-solid fa-magnifying-glass absolute left-4 top-3.5 text-gray-400 text-sm group-focus-within:text-blue-500 transition-colors"></i>
                            </div>

                            <!-- New Ticket Button -->
                            <button 
                                @click="openCreateModal"
                                class="bg-gradient-to-r from-blue-600 to-blue-700 hover:from-blue-700 hover:to-blue-800 text-white px-5 py-2.5 rounded-xl text-sm font-semibold shadow-lg shadow-blue-500/30 flex items-center justify-center gap-2 transition-all duration-200 active:scale-95 hover:shadow-xl hover:shadow-blue-500/40">
                                <i class="fa-solid fa-plus"></i> 
                                <span>New Ticket</span>
                            </button>
                        </div>
                    </div>
                </div>

                <!-- Status Filter Tabs -->
                <div class="bg-white rounded-2xl shadow-sm border border-gray-100 p-2 mb-6 overflow-x-auto">
                    <div class="flex space-x-1 min-w-max">
                        <button 
                            @click="changeStatus(null)"
                            :class="[
                                !filters.status 
                                    ? 'bg-gradient-to-r from-blue-500 to-blue-600 text-white shadow-md shadow-blue-500/30' 
                                    : 'text-gray-600 hover:bg-gray-50'
                            ]"
                            class="px-5 py-2.5 text-sm font-semibold rounded-xl transition-all duration-200 flex items-center gap-2 whitespace-nowrap">
                            <i class="fa-solid fa-border-all text-xs"></i>
                            <span>All Tickets</span>
                        </button>

                        <button 
                            v-for="item in statuses" 
                            :key="item.ID" 
                            @click="changeStatus(item.ID)"
                            :class="[
                                filters.status == item.ID 
                                    ? 'bg-gradient-to-r from-blue-500 to-blue-600 text-white shadow-md shadow-blue-500/30' 
                                    : 'text-gray-600 hover:bg-gray-50'
                            ]"
                            class="px-5 py-2.5 text-sm font-semibold rounded-xl transition-all duration-200 flex items-center gap-2 whitespace-nowrap">
                            <i class="fa-solid fa-circle text-[6px]"></i>
                            <span>{{ item.Name }}</span>
                        </button>
                    </div>
                </div>

                <!-- Tickets Table -->
                <div class="bg-white rounded-2xl border border-gray-100 shadow-lg overflow-hidden backdrop-blur-sm">
                    <TicketTable 
                        :items="tickets" 
                        :isLoading="isLoading" 
                        @view="handleView" 
                        @edit="handleEdit"
                        @delete="handleDelete" 
                    />
                </div>

                <!-- Pagination -->
                <div class="mt-6">
                    <Pagination 
                        v-if="pagination.totalPages > 1 && !isLoading" 
                        :pagination="pagination"
                        :totalPagesArray="totalPagesArray" 
                        @change-page="changePage" 
                    />

                    <!-- Results Count -->
                    <div v-else-if="tickets.length > 0 && !isLoading" 
                        class="bg-white rounded-xl border border-gray-100 shadow-sm px-4 py-3 text-sm text-gray-600 flex items-center justify-center gap-2">
                        <i class="fa-solid fa-check-circle text-green-500"></i>
                        <span>แสดง <span class="font-semibold text-gray-900">{{ pagination.totalRecords || 0 }}</span> รายการ</span>
                    </div>
                </div>
            </div>

            <!-- Ticket Modal -->
            <TicketModal 
                :isOpen="isTicketModalOpen"
                :formData="formData"
                :ticketCats="ticketCats"
                :priorities="ticketPriorities"
                :status_ticket="statuses"
                :office_ticket="officers"
                @close="closeTicketModal"
                @save="handleSave"
            />
        </div>
    </div>
</template>

<script setup>
import { Us_useTicket } from '@/composables/us_/ticket/useTicket';
import { useTickeStatus } from '@/composables/us_/ticket/useTickeStatus'
import { onMounted } from 'vue';
import { useTicketForm } from '@/composables/ticket/useTicketForm';

import TicketTable from '@/components/users/tickets/TicketTable.vue';
import TicketModal from '@/components/users/tickets/TicketModal.vue';
import Pagination from '@/components/admin/users/Pagination.vue';

const {
    isLoading,
    tickets,
    filters,
    pagination,
    changePage,
    totalPagesArray,
    fetchTickets,
    ticketCats,
    fetchcategories,
    ticketPriorities,
    fetchTicketPriorities,
    officers,
    fetchOfficer,
    handleSaveTicket,
    handleDeleteTicket
} = Us_useTicket()

const { statuses, fetchStatuses } = useTickeStatus();

const {
    isTicketModalOpen,
    formData,
    openCreateModal,
    openTicketModal,
    closeTicketModal,
} = useTicketForm();

const changeStatus = (id) => {
    filters.value.status = id ? id.toString() : '';
    pagination.value.currentPage = 1;
    fetchTickets();
};

const handleView = (item) => openTicketModal(item, 'view');
const handleEdit = (item) => openTicketModal(item, 'edit');

const handleDelete = async (item) => {
    await handleDeleteTicket(item.id, item.title)
};

const handleSave = async () => {
    const payload = { ...formData.value };
    if (payload.ID !== null && payload.ID !== 0) {
        delete payload.status_id;
        delete payload.assigned_to;
    }
    await handleSaveTicket(payload, closeTicketModal)
};

onMounted(async () => {
    await Promise.all([
        fetchTickets(),
        fetchStatuses(),
        fetchcategories(),
        fetchTicketPriorities(),
        fetchOfficer(),
    ]);
})
</script>

<style scoped>
/* Custom scrollbar for status tabs */
.overflow-x-auto::-webkit-scrollbar {
    height: 6px;
}

.overflow-x-auto::-webkit-scrollbar-track {
    background: #f1f5f9;
    border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb {
    background: #cbd5e1;
    border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb:hover {
    background: #94a3b8;
}
</style>