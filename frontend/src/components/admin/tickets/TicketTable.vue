<template>
  <div class="overflow-hidden bg-white rounded-xl shadow-sm border border-gray-100">
    <table class="w-full text-left border-collapse">
      <thead class="bg-gray-50/50 border-b border-gray-100">
        <tr>
          <th class="px-6 py-4 text-xs font-bold text-gray-400 uppercase tracking-wider">Ticket Details</th>
          <th class="px-6 py-4 text-xs font-bold text-gray-400 uppercase tracking-wider">Requester</th>
          <th class="px-6 py-4 text-xs font-bold text-gray-400 uppercase tracking-wider">Priority</th>
          <th class="px-6 py-4 text-xs font-bold text-gray-400 uppercase tracking-wider">Status</th>
          <th class="px-6 py-4 text-xs font-bold text-gray-400 uppercase tracking-wider">Assignee</th>
          <th class="px-6 py-4 text-right text-xs font-bold text-gray-400 uppercase tracking-wider">Created</th>
          <th class="px-6 py-4 text-center text-xs font-bold text-gray-400 uppercase tracking-wider">Actions</th>
        </tr>
      </thead>
      
      <tbody class="divide-y divide-gray-50">
        <tr v-if="isLoading">
          <td colspan="7" class="px-6 py-12 text-center">
            <div class="flex flex-col items-center gap-2">
              <i class="fa-solid fa-spinner fa-spin text-2xl text-blue-500"></i>
              <span class="text-sm text-gray-500 font-medium">Loading tickets...</span>
            </div>
          </td>
        </tr>

        <tr v-else-if="items.length === 0">
          <td colspan="7" class="px-6 py-12 text-center text-gray-400">
             <i class="fa-solid fa-inbox text-3xl mb-3 block opacity-20"></i>
             <p class="text-sm">No tickets found</p>
          </td>
        </tr>

        <tr 
          v-for="item in items" 
          :key="item.id" 
          class="group hover:bg-blue-50/30 transition-all duration-200"
        >
          <td class="px-6 py-4">
            <div class="flex flex-col gap-1">
              <span class="text-sm font-semibold text-gray-800 group-hover:text-blue-600 transition-colors">
                {{ item.title }}
              </span>
              <div class="flex items-center gap-2">
                <span class="text-[10px] px-1.5 py-0.5 bg-gray-100 text-gray-500 rounded font-medium uppercase italic">
                  {{ item.category_name }}
                </span>
              </div>
            </div>
          </td>
          
          <td class="px-6 py-4">
            <div class="flex items-center gap-3">
              <div class="h-8 w-8 rounded-full bg-linear-to-tr  from-blue-500 to-indigo-500 flex items-center justify-center shadow-sm border-2 border-white">
                <span class="text-white text-xs font-bold">{{ item.requester.charAt(0).toUpperCase() }}</span>
              </div>
              <span class="text-sm text-gray-600 font-medium">{{ item.requester }}</span>
            </div>
          </td>

          <td class="px-6 py-4">
            <div class="flex items-center gap-2 text-sm" :style="{ color: item.priority_color }">
              <i class="fa-solid text-[8px]" :class="item.priority_icon"></i>
              <span class="font-medium text-gray-700">{{ item.priority_name }}</span>
            </div>
          </td>

          <td class="px-6 py-4">
            <span 
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold border uppercase tracking-tighter"
              :style="{ color: item.status_color, backgroundColor: item.status_color + '15', borderColor: item.status_color + '25' }"
            >
              <i class="fa-solid text-[8px] " :class="item.status_icon"></i>{{ item.status_name }}
            </span>
          </td>

          <td class="px-6 py-4 text-sm">
            <div v-if="item.assigned_to" class="flex items-center gap-1.5 text-gray-600">
               <i class="fa-solid fa-user-check text-xs text-blue-400"></i>
               {{ item.assigned_to }}
            </div>
            <span v-else class="text-gray-300 italic text-xs">Waiting...</span>
          </td>

          <td class="px-6 py-4 text-right">
            <span class="text-xs text-gray-400 font-medium bg-gray-50 px-2 py-1 rounded">
               {{ getTimeSinceCreation(item.date) }}
            </span>
          </td>

          <td class="px-6 py-4">
            <div class="flex items-center justify-center gap-1 group-hover:opacity-100 transition-opacity duration-200">
              <button 
                @click="$emit('view', item)" 
                class="cursor-pointer p-2 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors"
                title="View"
              >
                <i class="fa-solid fa-eye text-sm"></i>
              </button>

              <button 
                @click="$emit('edit', item)" 
                class=" cursor-pointer p-2 text-gray-400 hover:text-green-600 hover:bg-green-50 rounded-lg transition-colors"
                title="Edit"
              >
                <i class="fa-solid fa-pen-to-square text-sm"></i>
              </button>

              <button 
                v-if="!item.is_deleted"
                @click="$emit('delete', item)" 
                class="cursor-pointer p-2 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                title="Delete"
              >
                <i class="fa-solid fa-trash text-sm"></i>
              </button>

              <button 
                v-else
                @click="$emit('restore', item)" 
                class="cursor-pointer p-2 text-gray-400 hover:text-yellow-600 hover:bg-yellow-50 rounded-lg transition-colors"
                title="Restore"
              >
                <i class="fa-solid fa-trash-arrow-up text-sm"></i>
              </button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { useUsers } from '@/composables/users/useUsers';
const { getTimeSinceCreation } = useUsers();

const props = defineProps({
  items: { type: Array, required: true, default: () => [] },
  isLoading: { type: Boolean, default: false }
});

defineEmits(['view', 'edit', 'delete', 'restore']);
</script>