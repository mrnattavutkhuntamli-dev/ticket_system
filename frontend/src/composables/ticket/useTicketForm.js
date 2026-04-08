import { ref } from 'vue';
export function useTicketForm() {
    const isTicketModalOpen = ref(false); // ต้องเป็น false เท่านั้น

    const formData = ref({
        ID: null,
        title: '',
        description: '',
        category_id: null,
        priority_id: null,
        status_id: 1,
        assigned_to:null,
        mode: '' // 'create', 'edit', 'view'
    });

    const openCreateModal = () => {
        resetForm();
        formData.value.mode = 'create';
        isTicketModalOpen.value = true;
    };

    const openTicketModal = async(ticket, mode = 'view') => {
        const parseID = (val) => {
                const id = val?.ID || val?.id || val; 
                return id ? Number(id) : null;
            };
        formData.value = {
            ID: ticket.ID || ticket.id,
            title: ticket.Title || ticket.title,
            description: ticket.Description || ticket.description,
            category_id: parseID(ticket.CategoryID || ticket.category_id),
            priority_id: parseID(ticket.PriorityID || ticket.priority_ID),
            status_id: parseID(ticket.StatusID || ticket.status_id),
            assigned_to: parseID( ticket.assigned_to_id || null),
            mode: mode
        };
        // console.log(formData)
        isTicketModalOpen.value = true;
    };

    const closeTicketModal = () => {
        isTicketModalOpen.value = false;
        resetForm();
    };

    const resetForm = () => {
        formData.value = {
            ID: null,
            title: '',
            description: '',
            category_id: null,
            priority_id: null,
            status_id: 1,
            assigned_to:null,
            mode: ''
        };
    };

    return {
        isTicketModalOpen,
        formData,
        openCreateModal,
        openTicketModal,
        closeTicketModal,
        resetForm
    };
}