import { ref, computed} from "vue"

export function useDepartmentForm() {
    // Modal State
    const isDepModalOpen = ref(false);

    // Form Data
    const formData = ref({
        ID:null,
        name:'',
        description:'',
        Titlemsg: '' // 'create', 'edit', 'view'
    })

    // Validation Errors
    const errors = ref({
        name:null,
        description:null
    })

    // Computed
    const isEditMode = computed(() => formData.value.Titlemsg === 'edit');
    const isViewMode = computed(() => formData.value.Titlemsg === 'view');
    const isCreateMode = computed(() => !formData.value.ID && formData.value.Titlemsg !== 'view');

    const resetForm = () => {
        formData.value = {
            ID: null,
            name: '',
            description: '',
            Titlemsg: ''
        };
        errors.value = {
            name: null,
            description:null
        };
    };

    const openDepModal = (Dep = null) => {
        if(Dep) {
            formData.value = {
                ID:Dep.ID || null,
                name:Dep.name || '',
                description:Dep.description||'',
                Titlemsg:Dep.Titlemsg || 'edit'
            }
        }else {
            resetForm()
            formData.value.Titlemsg = 'create'
        }
        errors.value = {
            name: null,
            description:null
        };
        isDepModalOpen.value = true
    }

    const closeDepModal = () => {
        isDepModalOpen.value = false;
        resetForm();
    }

    const validateName = () => {
        errors.value.name = null;
        
        if (!formData.value.name || formData.value.name.trim() === '') {
            errors.value.name = 'Name is required.';
            return false;
        }
        
        if (formData.value.name.length < 2) {
            errors.value.name = 'Name must be at least 2 characters long.';
            return false;
        }
        
        return true;
    };

    const validateForm = () => {
        const isNameValid = validateName();
        return isNameValid 
    };

    return {
        formData,
        isDepModalOpen,
        errors,
        isEditMode,
        isViewMode,
        isCreateMode,
        openDepModal,
        closeDepModal,
        resetForm,
        validateForm,
        validateName,
    };
}