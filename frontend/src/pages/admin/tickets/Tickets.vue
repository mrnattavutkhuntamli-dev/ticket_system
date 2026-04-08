<template>
    <div class="flex-1 overflow-auto p-8">
        <div class="max-w-7xl mx-auto">
            <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
                <div>
                    <h2 class="text-2xl font-bold text-gray-900">Tickets Management</h2>
                    <p class="text-sm text-gray-500 mt-1">รายการแจ้งซ่อมทั้งหมดในระบบ</p>
                </div>

                <div class="flex gap-3 w-full md:w-auto">
                    <div class="relative w-full md:w-64">
                        <input type="text" v-model="filters.search" placeholder="Search..."
                            @input="fetchTickets"
                            class="w-full pl-9 pr-4 py-2 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-blue-500 outline-none">
                        <i class="fa-solid fa-magnifying-glass absolute left-3 top-2.5 text-gray-400 text-xs"></i>
                    </div>

                    <button @click="openCreateModal"
                        class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center gap-2 transition active:scale-95">
                        <i class="fa-solid fa-plus"></i> New Ticket
                    </button>
                </div>
            </div>

            <div class="flex space-x-1 bg-white p-1 rounded-lg border border-gray-200 shadow-sm mb-6 w-fit">
                <button @click="changeStatus(null)" 
                    :class="[!filters.status ? 'bg-blue-50 text-blue-700' : 'text-gray-500']"
                    class="px-4 py-1.5 text-sm font-medium rounded-md transition">
                    All
                </button>
                
                <button v-for="item in statuses" :key="item.ID" 
                    @click="changeStatus(item.ID)"
                    :class="[filters.status == item.ID ? 'bg-blue-50 text-blue-700' : 'text-gray-500']"
                    class="px-4 py-1.5 text-sm font-medium hover:bg-gray-50 rounded-md transition">
                    {{ item.Name }}
                </button>
            </div>

            <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
                <TicketTable 
                    :items="tickets" 
                    :isLoading="isLoading" 
                    @view="handleView"
                    @edit="handleEdit"
                    @delete="handleDelete"
                />
                
              
            </div>
             <Pagination v-if="pagination.totalPages > 1 && !isLoading" 
                :pagination="pagination"
                :totalPagesArray="totalPagesArray" 
                @change-page="changePage" />
            
            <div v-else-if="tickets.length > 0 && !isLoading" class="mt-2 text-sm text-gray-600">
                Showing {{ pagination.totalRecords || 0 }} result(s).
            </div>
        </div>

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
</template>

<script setup>
    import { onMounted } from 'vue';
    import { useTicket } from '@/composables/ticket/useTicket';
    import { useStatus } from '@/composables/status/useStatus';
    import { useTicketCat } from '@/composables/ticket/useTicketCat';
    import { useTicketPriorities } from '@/composables/ticket/useTicketPriorities';
    import { useTicketForm } from '@/composables/ticket/useTicketForm';

    import TicketModal from '@/components/admin/tickets/TicketModal.vue';
    import TicketTable from '@/components/admin/tickets/TicketTable.vue';
    import Pagination from '@/components/admin/users/Pagination.vue';

    const { 
        tickets,
        isLoading,
        filters,
        officers,
        pagination,
        totalPagesArray,
        fetchTickets,
        fetchOfficer,
        changePage,
        handleSaveTicket,
        handleDeleteTicket

    } = useTicket();

    const { statuses, fetchStatuses } = useStatus();
    
    const { ticketCats, fetchTicketCats } = useTicketCat();
    const { ticketPriorities, fetchTicketPriorities } = useTicketPriorities();

    const {
        isTicketModalOpen,
        formData,
        openCreateModal,
        openTicketModal,
        closeTicketModal,
    } = useTicketForm();

    // Handlers
    const handleView = (item) => openTicketModal(item, 'view');
    const handleEdit = (item) => openTicketModal(item, 'edit');
    
    const handleDelete = async (item) => {
        await handleDeleteTicket(item.id,item.title)
    };

    const handleSave = async () => {
        await handleSaveTicket(formData.value, closeTicketModal);
    };

  
    const changeStatus = (id) => {
        // ถ้า id เป็น null (ปุ่ม All) ให้เซ็ตเป็นค่าว่างเพื่อให้ backend ข้าม filter นี้
        filters.value.status = id ? id.toString() : ''; 
        // ทุกครั้งที่เปลี่ยน Filter ต้องกลับไปหน้า 1 เสมอ
        pagination.value.currentPage = 1; 
        
        fetchTickets();
    };

    onMounted(async () => {
        await Promise.all([
            fetchTickets(),
            fetchStatuses(),
            fetchTicketCats(),
            fetchTicketPriorities(),
            fetchOfficer()
        ]);
    });
</script>