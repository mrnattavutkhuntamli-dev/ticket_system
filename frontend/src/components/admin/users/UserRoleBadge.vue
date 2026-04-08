<!-- src/components/admin/UserRoleBadge.vue -->
<template>
    <span 
        :class="badgeClass"
        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border"
    >
        {{ formattedRole }}
    </span>
</template>

<script setup>
import { computed } from 'vue';

const props = defineProps({
    role: {
        type: String,
        required: true
    }
});

const badgeClass = computed(() => {
    const classes = {
        admin: 'bg-purple-100 text-purple-800 border-purple-200',
        officer: 'bg-yellow-100 text-yellow-800 border-yellow-200',
        user: 'bg-gray-100 text-gray-800 border-gray-200',
    };
    return classes[props.role] || 'bg-gray-100 text-gray-800 border-gray-200';
});

const formattedRole = computed(() => {
    return props.role.charAt(0).toUpperCase() + props.role.slice(1);
});
</script>