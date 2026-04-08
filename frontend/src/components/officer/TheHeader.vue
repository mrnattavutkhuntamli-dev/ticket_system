<script setup>
import { computed } from 'vue';
import { useRoute, RouterLink } from 'vue-router';

const emit = defineEmits(['toggleSidebar']);
const route = useRoute();

const breadcrumbItems = computed(() => {
    const items = route.meta.breadcrumb || [];
    return items.map((item, index) => ({
        text: item.text,
        to: item.to,
        isLink: index < items.length - 1 
    }));
});
</script>

<template>
    <header class="h-16 bg-white border-b border-slate-200/60 flex items-center justify-between px-4 sm:px-6 lg:px-8 shrink-0 shadow-sm backdrop-blur-sm sticky top-0 z-20">
        <div class="flex items-center gap-4">
            <!-- Toggle Button -->
            <button 
                @click="emit('toggleSidebar')"
                class="group p-2 text-slate-600 hover:text-blue-600 focus:outline-none transition-all duration-200 rounded-lg hover:bg-blue-50 active:scale-95"
            >
                <i class="fa-solid fa-bars text-xl group-hover:rotate-90 transition-transform duration-300"></i>
            </button>
            
            <!-- Breadcrumb -->
            <nav class="flex items-center gap-2 text-sm" aria-label="Breadcrumb">
                <template v-for="(item, index) in breadcrumbItems" :key="index">
                    <!-- Link Item -->
                    <RouterLink 
                        v-if="item.isLink" 
                        :to="item.to" 
                        class="group px-2 py-1 text-slate-600 hover:text-blue-600 rounded-md hover:bg-blue-50 transition-all duration-200 font-medium"
                    >
                        {{ item.text }}
                    </RouterLink>

                    <!-- Current Item -->
                    <span 
                        v-else 
                        class="px-3 py-1.5 bg-gradient-to-r from-blue-600 to-blue-500 text-white rounded-lg font-semibold shadow-md shadow-blue-500/20"
                    >
                        {{ item.text }}
                    </span>

                    <!-- Separator -->
                    <i 
                        v-if="index < breadcrumbItems.length - 1" 
                        class="fa-solid fa-chevron-right text-xs text-slate-400"
                    ></i>
                </template>

                <!-- Fallback -->
                <div 
                    v-if="breadcrumbItems.length === 0"
                    class="flex items-center gap-2 text-slate-700"
                >
                    <i class="fa-solid fa-house text-sm text-blue-500"></i>
                    <span class="font-semibold">Dashboard</span>
                </div>
            </nav>
        </div>

      
    </header>
</template>