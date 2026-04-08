// src/composables/useUserForm.js
import { ref, computed } from 'vue';

export function useUserForm() {
    // Modal State
    const isUserModalOpen = ref(false);
    const isPasswordVisible = ref(false);
    
    // Form Data
    const formData = ref({
        ID: null,
        name: '',
        email: '',
        password: '',
        role: '',
        DepartmentID: '',
        Titlemsg: '' // 'create', 'edit', 'view'
    });
    
    // Validation Errors
    const errors = ref({
        name: null,
        email: null,
        password: null,
        role: null,
        DepartmentID: null,
    });
    
    // Computed
    const isEditMode = computed(() => formData.value.Titlemsg === 'edit');
    const isViewMode = computed(() => formData.value.Titlemsg === 'view');
    const isCreateMode = computed(() => !formData.value.ID && formData.value.Titlemsg !== 'view');
    
    // Methods
    const resetForm = () => {
        formData.value = {
            ID: null,
            name: '',
            email: '',
            password: '',
            role: '',
            DepartmentID: '',
            Titlemsg: ''
        };
        errors.value = {
            name: null,
            email: null,
            password: null,
            role: null,
            DepartmentID: null,
        };
    };
    
    const openUserModal = (user = null) => {
        if (user) {
            formData.value = {
                ID: user.ID || null,
                name: user.Name || '',
                email: user.Email || '',
                password: '',
                role: user.Role || '',
                DepartmentID: user.DepartmentID || '',
                Titlemsg: user.Titlemsg || 'edit'
            };
        } else {
            resetForm();
            formData.value.Titlemsg = 'create';
        }
        
        errors.value = {
            name: null,
            email: null,
            password: null,
            role: null,
            DepartmentID: null,
        };
        
        isPasswordVisible.value = false;
        isUserModalOpen.value = true;
    };
    
    const closeUserModal = () => {
        isUserModalOpen.value = false;
        resetForm();
    };
    
    const togglePasswordVisibility = () => {
        isPasswordVisible.value = !isPasswordVisible.value;
    };
    
    // Validation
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
    
    const validateEmail = () => {
        errors.value.email = null;
        
        if (!formData.value.email || formData.value.email.trim() === '') {
            errors.value.email = 'Email is required.';
            return false;
        }
        
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        if (!emailRegex.test(formData.value.email)) {
            errors.value.email = 'Please enter a valid email address.';
            return false;
        }
        
        return true;
    };
    
    const validatePassword = () => {
        errors.value.password = null;
        
        // ถ้าเป็นโหมดสร้างใหม่ ต้องมี password
        if (isCreateMode.value) {
            if (!formData.value.password) {
                errors.value.password = 'Password is required.';
                return false;
            }
            
            if (formData.value.password.length < 6) {
                errors.value.password = 'Password must be at least 6 characters long.';
                return false;
            }
        }
        
        // ถ้าเป็นโหมดแก้ไขและมีการกรอก password
        if (isEditMode.value && formData.value.password) {
            if (formData.value.password.length < 6) {
                errors.value.password = 'Password must be at least 6 characters long.';
                return false;
            }
        }
        
        return true;
    };
    
    const validateRole = () => {
        errors.value.role = null;
        
        if (!formData.value.role || formData.value.role === '') {
            errors.value.role = 'Role is required.';
            return false;
        }
        
        const validRoles = ['admin', 'officer', 'user'];
        if (!validRoles.includes(formData.value.role)) {
            errors.value.role = 'Please select a valid role.';
            return false;
        }
        
        return true;
    };
    
    const validateDepartment = () => {
        errors.value.DepartmentID = null;
        
        if (!formData.value.DepartmentID || formData.value.DepartmentID === '') {
            errors.value.DepartmentID = 'Department is required.';
            return false;
        }
        
        return true;
    };
    
    const validateForm = () => {
        const isNameValid = validateName();
        const isEmailValid = validateEmail();
        const isPasswordValid = validatePassword();
        const isRoleValid = validateRole();
        const isDepartmentValid = validateDepartment();
        
        return isNameValid && isEmailValid && isPasswordValid && isRoleValid && isDepartmentValid;
    };
    
    return {
        formData,
        isUserModalOpen,
        isPasswordVisible,
        errors,
        isEditMode,
        isViewMode,
        isCreateMode,
        openUserModal,
        closeUserModal,
        togglePasswordVisibility,
        resetForm,
        validateForm,
        validateName,
        validateEmail,
        validatePassword,
        validateRole,
        validateDepartment
    };
}