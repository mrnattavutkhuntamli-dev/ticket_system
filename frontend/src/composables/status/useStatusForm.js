import { ref, computed } from 'vue';

export function useStatusForm() {

    // Modal State
    const isStatusModalOpen = ref(false);
    // Form Data
    const formData = ref({
        ID: null,
        name: '',
        Icon: '',
        Colorstatus: '',
        SystemCode:'',
        description: '',
        Titlemsg: '' // 'create', 'edit', 'view'
    });

    // Validation Errors
    const errors = ref({
        name: null,
        Icon: null,
        Colorstatus: null,
        SystemCode:null,
        description: null
    });

    // Computed
    const isEditMode = computed(() => formData.value.Titlemsg === 'edit');
    const isViewMode = computed(() => formData.value.Titlemsg === 'view');
    const isCreateMode = computed(() => !formData.value.ID && formData.value.Titlemsg !== 'view');


    const resetForm = () => {
        formData.value = {
            ID: null,
            name: '',
            Icon: '',
            Colorstatus: '',
            SystemCode:'',
            description: '',
            Titlemsg: ''
        };
        errors.value = {
            name: null,
            Icon: null,
            Colorstatus: null,
            SystemCode:null,
            description: null
        };
    }

    const openStatusModal = (status = null) => {
        if (status) {
            formData.value = {
                ID: status.ID || null,
                name: status.name || '',
                Icon: status.Icon || '',
                Colorstatus: status.Colorstatus || '',
                SystemCode: status.SystemCode || '',
                description: status.description || '',
                Titlemsg: status.Titlemsg || 'edit'
            }
        } else {
            resetForm()
            formData.value.Titlemsg = 'create'
        }
        errors.value = {
            name: null,
            Icon: null, 
            Colorstatus: null,
            SystemCode:null,
            description: null
        };
        isStatusModalOpen.value = true
    }

    const closeStatusModal = () => {
        isStatusModalOpen.value = false;
        resetForm();
    }

    return {
        isStatusModalOpen,
        formData,
        errors,
        isEditMode,
        isViewMode,
        isCreateMode,   
        openStatusModal,
        closeStatusModal,
        resetForm
    }
}