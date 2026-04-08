import { ref, computed } from 'vue';

export function usePrioritesForm() {

    // Modal State
    const isPrioritiesModalOpen = ref(false); // Form Data
    const formData = ref({
        ID: null,
        name: '',
        weight:0,
        icon: '',
        description: '',
        description: '',
        Titlemsg: '' // 'create', 'edit', 'view'
    });

    const errors = ref({
        name: null,
        weight: null,
        icon: null,
        description: null,
    })


    const isEditMode = computed(() => formData.value.Titlemsg === 'edit');
    const isViewMode = computed(() => formData.value.Titlemsg === 'view');
    const isCreateMode = computed(() => !formData.value.ID && formData.value.Titlemsg !== 'view');


    const resetForm = () => {
        formData.value = {
            ID: null,
            name: '',
            weight:0,
            icon: '',
            description: '',
            Titlemsg: ''
        };
        errors.value = {
            name: null,
            weight: null,
            icon: null,
            description: null,
        };
    }

    const  openPrioritiesModal = (priority = null) => {
        if (priority) {
            formData.value = {
                ID: priority.ID || null,
                name: priority.name || '',
                weight: priority.weight || 0,
                icon: priority.icon || '',
                description: priority.description || '',
                Titlemsg: 'edit'
            };
        } else {
            resetForm();
            formData.value.Titlemsg = 'create';
        }
        errors.value = {
            name: null,
            weight: null,
            icon: null,
            description: null,
        };
        isPrioritiesModalOpen.value = true;
    }

    const closePrioritiesModal = () => {
        isPrioritiesModalOpen.value = false;
        resetForm();
    }

    return {
        isPrioritiesModalOpen,
        formData,
        errors,
        isEditMode,
        isViewMode,
        isCreateMode,
        openPrioritiesModal,
        closePrioritiesModal,
        resetForm
    }
}