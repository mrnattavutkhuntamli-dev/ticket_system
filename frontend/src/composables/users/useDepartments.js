// src/composables/useDepartments.js
import { ref } from 'vue';
import axios from 'axios';
import apiBaseUrl, { getAuthHeaders } from '@/composables/getServerApi';

export function useDepartments() {
    const apiUrl = apiBaseUrl();
    const headers = getAuthHeaders();
    
    // State
    const departments = ref([]);
    const isLoading = ref(false);
    const error = ref(null);
    
    // Methods
    const fetchDepartments = async () => {
        isLoading.value = true;
        error.value = null;
        
        try {
            const response = await axios.get(`${apiUrl}/admin/departments`, {
                headers: headers
            });
            
            // รองรับทั้ง response.data.response.departments และ response.data.departments
            departments.value = response.data.response?.departments || response.data.departments || [];
            
        } catch (err) {
            console.error('Error fetching departments:', err);
            error.value = err.response?.data?.message || 'Failed to fetch departments';
            departments.value = [];
        } finally {
            isLoading.value = false;
        }
    };
    
    const getDepartmentById = (id) => {
        return departments.value.find(dept => dept.ID === id);
    };
    
    const getDepartmentName = (id) => {
        const dept = getDepartmentById(id);
        return dept ? dept.Name : 'N/A';
    };
    
    return {
        departments,
        isLoading,
        error,
        fetchDepartments,
        getDepartmentById,
        getDepartmentName
    };
}