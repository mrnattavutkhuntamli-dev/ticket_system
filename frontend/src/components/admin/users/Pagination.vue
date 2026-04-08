<!-- src/components/admin/Pagination.vue -->
<template>
    <div class="mt-6 bg-white rounded-2xl border border-gray-100 shadow-sm p-4">
        <div class="flex flex-col sm:flex-row justify-between items-center gap-4">
            <!-- Results Info -->
            <div class="flex items-center gap-1.5 text-sm text-gray-600 order-2 sm:order-1">
                <i class="fa-solid fa-list-ul text-xs text-gray-400"></i>
                <span>Showing</span>
                <span class="inline-flex items-center px-2.5 py-1 bg-gradient-to-r from-blue-50 to-blue-100 text-blue-700 rounded-lg font-bold text-xs border border-blue-200">
                    {{ startRecord }}
                </span>
                <span>to</span>
                <span class="inline-flex items-center px-2.5 py-1 bg-gradient-to-r from-blue-50 to-blue-100 text-blue-700 rounded-lg font-bold text-xs border border-blue-200">
                    {{ endRecord }}
                </span>
                <span>of</span>
                <span class="inline-flex items-center px-2.5 py-1 bg-gradient-to-r from-purple-50 to-purple-100 text-purple-700 rounded-lg font-bold text-xs border border-purple-200">
                    {{ totalRecordsFormatted || 0 }}
                </span>
                <span>results</span>
            </div>

            <!-- Pagination Buttons -->
            <nav class="flex items-center gap-1.5 order-1 sm:order-2" aria-label="Pagination">
                <!-- Previous Button -->
                <button 
                    @click="$emit('changePage', pagination.currentPage - 1)" 
                    :disabled="isFirstPage"
                    :class="{ 
                        'opacity-40 cursor-not-allowed': isFirstPage,
                        'hover:bg-gradient-to-r hover:from-blue-50 hover:to-blue-100 hover:border-blue-300 hover:text-blue-600 hover:shadow-md hover:scale-105': !isFirstPage
                    }"
                    class="group px-4 py-2.5 text-gray-600 bg-white border-2 border-gray-200 rounded-xl font-semibold transition-all duration-200 active:scale-95 flex items-center gap-2"
                >
                    <i class="fa-solid fa-chevron-left text-xs group-hover:animate-pulse"></i>
                    <span class="hidden sm:inline text-xs">Prev</span>
                </button>

                <!-- Page Numbers -->
                <div class="flex items-center gap-1">
                    <button 
                        v-for="page in totalPagesArray" 
                        :key="page" 
                        @click="$emit('changePage', page)"
                        :class="getPageButtonClass(page)"
                        class="min-w-[40px] h-10 px-3 py-2 leading-tight border-2 rounded-xl font-bold text-sm transition-all duration-200 active:scale-95"
                    >
                        {{ page }}
                    </button>
                </div>

                <!-- Next Button -->
                <button 
                    @click="$emit('changePage', pagination.currentPage + 1)"
                    :disabled="isLastPage"
                    :class="{ 
                        'opacity-40 cursor-not-allowed': isLastPage,
                        'hover:bg-gradient-to-r hover:from-blue-50 hover:to-blue-100 hover:border-blue-300 hover:text-blue-600 hover:shadow-md hover:scale-105': !isLastPage
                    }"
                    class="group px-4 py-2.5 text-gray-600 bg-white border-2 border-gray-200 rounded-xl font-semibold transition-all duration-200 active:scale-95 flex items-center gap-2"
                >
                    <span class="hidden sm:inline text-xs">Next</span>
                    <i class="fa-solid fa-chevron-right text-xs group-hover:animate-pulse"></i>
                </button>
            </nav>
        </div>

        <!-- Mobile Page Info -->
        <div class="sm:hidden mt-3 pt-3 border-t border-gray-100 text-center">
            <span class="text-xs text-gray-500 font-medium">
                Page 
                <span class="text-blue-600 font-bold">{{ pagination.currentPage }}</span> 
                of 
                <span class="text-gray-700 font-bold">{{ pagination.totalPages }}</span>
            </span>
        </div>
    </div>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
    pagination: {
        type: Object,
        required: true
    },
    totalPagesArray: {
        type: Array,
        required: true
    }
});

defineEmits(['changePage']);

const startRecord = computed(() => {
    return (props.pagination.currentPage - 1) * props.pagination.limit + 1;
});

const endRecord = computed(() => {
    return Math.min(
        props.pagination.currentPage * props.pagination.limit, 
        props.pagination.totalRecords
    );
});

const totalRecordsFormatted = computed(() => {
    return props.pagination.totalRecords.toLocaleString('th-TH');
});

const isFirstPage = computed(() => {
    return props.pagination.currentPage === 1;
});

const isLastPage = computed(() => {
    return props.pagination.currentPage === props.pagination.totalPages;
});

const getPageButtonClass = (page) => {
    if (page === props.pagination.currentPage) {
        return 'bg-gradient-to-r from-blue-600 to-blue-700 text-white border-blue-600 hover:from-blue-700 hover:to-blue-800 shadow-lg shadow-blue-500/30 scale-105';
    }
    return 'bg-white text-gray-700 border-gray-200 hover:bg-gradient-to-r hover:from-gray-50 hover:to-gray-100 hover:border-gray-300 hover:shadow-md hover:scale-105';
};
</script>

<style scoped>
/* Smooth animation for page changes */
@keyframes slideIn {
    from {
        opacity: 0;
        transform: translateY(-5px);
    }
    to {
        opacity: 1;
        transform: translateY(0);
    }
}

nav {
    animation: slideIn 0.3s ease-out;
}

/* Pulse animation for active page */
@keyframes subtlePulse {
    0%, 100% {
        transform: scale(1.05);
    }
    50% {
        transform: scale(1.08);
    }
}

button[class*="from-blue-600"]:hover {
    animation: subtlePulse 2s ease-in-out infinite;
}
</style>