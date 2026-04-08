<template>
  <div class="overflow-hidden bg-white rounded-2xl shadow-sm border border-gray-100">
    <div class="overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead class="bg-gradient-to-r from-gray-50 to-gray-100/50 border-b-2 border-gray-200">
          <tr>
            <th class="px-6 py-4 text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center gap-2">
                <i class="fa-solid fa-ticket text-blue-500"></i>
                Ticket Details
              </div>
            </th>
            <th class="px-6 py-4 text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center gap-2">
                <i class="fa-solid fa-user text-purple-500"></i>
                Requester
              </div>
            </th>
            <th class="px-6 py-4 text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center gap-2">
                <i class="fa-solid fa-flag text-orange-500"></i>
                Priority
              </div>
            </th>
            <th class="px-6 py-4 text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center gap-2">
                <i class="fa-solid fa-circle-dot text-green-500"></i>
                Status
              </div>
            </th>
            <th class="px-6 py-4 text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center gap-2">
                <i class="fa-solid fa-user-gear text-teal-500"></i>
                Assignee
              </div>
            </th>
            <th class="px-6 py-4 text-right text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center justify-end gap-2">
                <i class="fa-solid fa-clock text-indigo-500"></i>
                Created
              </div>
            </th>
            <th class="px-6 py-4 text-center text-xs font-extrabold text-gray-500 uppercase tracking-wider">
              <div class="flex items-center justify-center gap-2">
                <i class="fa-solid fa-sliders text-gray-500"></i>
                Actions
              </div>
            </th>
          </tr>
        </thead>

        <tbody class="divide-y divide-gray-100">
          <!-- Loading State -->
          <tr v-if="isLoading">
            <td colspan="7" class="px-6 py-16 text-center">
              <div class="flex flex-col items-center gap-4">
                <div class="relative">
                  <div class="w-16 h-16 border-4 border-blue-200 border-t-blue-600 rounded-full animate-spin"></div>
                  <i class="fa-solid fa-ticket absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 text-blue-600 text-xl"></i>
                </div>
                <div class="flex flex-col gap-1">
                  <span class="text-sm text-gray-700 font-semibold">Loading tickets...</span>
                  <span class="text-xs text-gray-400">Please wait a moment</span>
                </div>
              </div>
            </td>
          </tr>

          <!-- Empty State -->
          <tr v-else-if="items.length === 0">
            <td colspan="7" class="px-6 py-20 text-center">
              <div class="flex flex-col items-center gap-4">
                <div class="w-20 h-20 rounded-full bg-gradient-to-br from-gray-100 to-gray-200 flex items-center justify-center">
                  <i class="fa-solid fa-inbox text-4xl text-gray-300"></i>
                </div>
                <div class="flex flex-col gap-1">
                  <p class="text-base font-semibold text-gray-600">No tickets found</p>
                  <p class="text-sm text-gray-400">Try adjusting your filters or create a new ticket</p>
                </div>
              </div>
            </td>
          </tr>

          <!-- Data Rows -->
          <tr v-for="item in items" :key="item.id" 
              class="group hover:bg-gradient-to-r hover:from-blue-50/50 hover:to-transparent transition-all duration-300 border-l-4 border-transparent hover:border-blue-500 hover:shadow-sm">
            
            <!-- Ticket Details -->
            <td class="px-6 py-5">
              <div class="flex flex-col gap-2">
                <span class="text-sm font-bold text-gray-800 group-hover:text-blue-600 transition-colors line-clamp-1">
                  {{ item.title }}
                </span>
                <div class="flex items-center gap-2">
                  <span class="inline-flex items-center gap-1.5 text-[11px] px-2.5 py-1 bg-gradient-to-r from-gray-100 to-gray-50 text-gray-600 rounded-lg font-semibold uppercase border border-gray-200">
                    <i class="fa-solid fa-tag text-[8px] text-gray-400"></i>
                    {{ item.category_name }}
                  </span>
                </div>
              </div>
            </td>

            <!-- Requester -->
            <td class="px-6 py-5">
              <div class="flex items-center gap-3">
                <div class="relative">
                  <div class="h-10 w-10 rounded-full bg-gradient-to-br from-blue-500 to-indigo-600 flex items-center justify-center shadow-lg shadow-blue-500/30 ring-2 ring-white">
                    <span class="text-white text-sm font-bold">{{ item.requester.charAt(0).toUpperCase() }}</span>
                  </div>
                  <div class="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 bg-green-500 rounded-full border-2 border-white"></div>
                </div>
                <div class="flex flex-col">
                  <span class="text-sm text-gray-700 font-semibold">{{ item.requester }}</span>
                  <span class="text-xs text-gray-400">Requester</span>
                </div>
              </div>
            </td>

            <!-- Priority -->
            <td class="px-6 py-5">
              <div class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg" 
                   :style="{ backgroundColor: item.priority_color + '15' }">
                <i class="fa-solid text-xs" :class="item.priority_icon" :style="{ color: item.priority_color }"></i>
                <span class="font-semibold text-sm" :style="{ color: item.priority_color }">{{ item.priority_name }}</span>
              </div>
            </td>

            <!-- Status -->
            <td class="px-6 py-5">
              <span class="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-bold border-2 uppercase tracking-tight shadow-sm"
                :style="{ 
                  color: item.status_color, 
                  backgroundColor: item.status_color + '10', 
                  borderColor: item.status_color + '40' 
                }">
                <i class="fa-solid text-[8px]" :class="item.status_icon"></i>
                <span>{{ item.status_name }}</span>
              </span>
            </td>

            <!-- Assignee -->
            <td class="px-6 py-5 text-sm">
              <div v-if="item.assigned_to" class="flex items-center gap-2">
                <div class="w-8 h-8 rounded-full bg-gradient-to-br from-teal-400 to-teal-600 flex items-center justify-center shadow-md">
                  <span class="text-white text-xs font-bold">{{ item.assigned_to.charAt(0).toUpperCase() }}</span>
                </div>
                <span class="text-gray-700 font-medium">{{ item.assigned_to }}</span>
              </div>
              <div v-else class="flex items-center gap-2 text-gray-300">
                <div class="w-8 h-8 rounded-full bg-gray-100 flex items-center justify-center border-2 border-dashed border-gray-300">
                  <i class="fa-solid fa-user-slash text-xs text-gray-300"></i>
                </div>
                <span class="italic text-xs font-medium">Unassigned</span>
              </div>
            </td>

            <!-- Created Date -->
            <td class="px-6 py-5 text-right">
              <div class="inline-flex items-center gap-2 text-xs text-gray-500 font-semibold bg-gray-50 px-3 py-2 rounded-lg border border-gray-200">
                <i class="fa-solid fa-calendar-days text-gray-400"></i>
                <span>{{ getTimeSinceCreation(item.date) }}</span>
              </div>
            </td>

            <!-- Actions -->
            <td class="px-6 py-5">
              <div class="flex items-center justify-center gap-1.5">
                <!-- View Button -->
                <button @click="$emit('view', item)"
                  class="group/btn cursor-pointer p-2.5 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded-xl transition-all duration-200 hover:shadow-md hover:scale-110 active:scale-95"
                  title="View Details">
                  <i class="fa-solid fa-eye text-sm group-hover/btn:animate-pulse"></i>
                </button>

                <!-- Edit Button -->
                <button @click="$emit('edit', item)" 
                  :disabled="item.status_name?.toLowerCase() !== 'open'" 
                  :class="[
                    'p-2.5 rounded-xl transition-all duration-200',
                    item.status_name?.toLowerCase() !== 'open'
                      ? 'text-gray-300 cursor-not-allowed bg-gray-50 opacity-50'
                      : 'text-gray-400 hover:text-green-600 hover:bg-green-50 cursor-pointer hover:shadow-md hover:scale-110 active:scale-95'
                  ]" 
                  title="Edit Ticket">
                  <i class="fa-solid fa-pen-to-square text-sm"></i>
                </button>

                <!-- Delete/Restore Button -->
                <button v-if="!item.is_deleted" 
                  @click="$emit('delete', item)"
                  :disabled="item.status_name?.toLowerCase() !== 'open'" 
                  :class="[
                    'p-2.5 rounded-xl transition-all duration-200',
                    item.status_name?.toLowerCase() !== 'open'
                      ? 'text-gray-300 cursor-not-allowed bg-gray-50 opacity-50'
                      : 'text-gray-400 hover:text-red-600 hover:bg-red-50 cursor-pointer hover:shadow-md hover:scale-110 active:scale-95'
                  ]" 
                  title="Delete Ticket">
                  <i class="fa-solid fa-trash text-sm"></i>
                </button>

                <button v-else 
                  @click="$emit('restore', item)" 
                  :disabled="item.status_name?.toLowerCase() !== 'open'"
                  :class="[
                    'p-2.5 rounded-xl transition-all duration-200',
                    item.status_name?.toLowerCase() !== 'open'
                      ? 'text-gray-300 cursor-not-allowed bg-gray-50 opacity-50'
                      : 'text-gray-400 hover:text-yellow-600 hover:bg-yellow-50 cursor-pointer hover:shadow-md hover:scale-110 active:scale-95'
                  ]" 
                  title="Restore Ticket">
                  <i class="fa-solid fa-trash-arrow-up text-sm"></i>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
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

<style scoped>
/* Smooth animations */
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

tbody tr {
  animation: fadeIn 0.3s ease-out;
}

/* Custom scrollbar */
.overflow-x-auto::-webkit-scrollbar {
  height: 8px;
}

.overflow-x-auto::-webkit-scrollbar-track {
  background: #f1f5f9;
  border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb {
  background: linear-gradient(to right, #3b82f6, #2563eb);
  border-radius: 10px;
}

.overflow-x-auto::-webkit-scrollbar-thumb:hover {
  background: linear-gradient(to right, #2563eb, #1d4ed8);
}

/* Line clamp for title */
.line-clamp-1 {
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>