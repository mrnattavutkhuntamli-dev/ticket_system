<!-- src/components/admin/UserStatusBadge.vue -->
<template>
    <span 
        :class="statusClass"
        class="flex items-center gap-1.5 text-xs font-medium"
    >
        <span :class="dotClass" class="w-2 h-2 rounded-full"></span>
        {{ statusText }}
    </span>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
    isActive: {
        type: Boolean,
        required: true
    }
});

const statusClass = computed(() => {
    return props.isActive ? 'text-green-700' : 'text-red-700';
});

const dotClass = computed(() => {
    return props.isActive ? 'bg-green-500' : 'bg-red-500';
});

const statusText = computed(() => {
    return props.isActive ? 'Active' : 'InActive';
});
</script>