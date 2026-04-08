<template>
    <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <table class="w-full text-left">
            <thead class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-gray-500 uppercase">
                <tr>
                    <th class="px-6 py-4 w-24">Weight</th>
                    <th class="px-6 py-4 w-1/4">Priority Name</th>
                    <th class="px-6 py-4">on/off</th>
                    <th class="px-6 py-4">SLA / Description</th>
                    <th class="px-6 py-4 text-right w-32">Action</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-100">
                <tr v-if="isLoading" class="text-center">
                    <td colspan="4" class="px-6 py-10 text-gray-500">
                        <i class="fa-solid fa-spinner fa-spin mr-2"></i> กำลังโหลดข้อมูล...
                    </td>
                </tr>
                <tr v-else-if="priorities.length === 0" class="text-center">
                    <td colspan="4" class="px-6 py-10 text-gray-500">ไม่พบข้อมูล</td>  
                </tr>
               
                <tr v-for="data in priorities" class="hover:bg-gray-50 transition">
                    <td class="px-6 py-4">
                        <div :class="data.BgColor, data.TextColor" class="w-8 h-8 rounded-full  flex items-center justify-center font-bold text-sm">{{ data.Weight }}</div>
                    </td>
                    <td class="px-6 py-4 font-medium" >
                        <span class="inline-flex items-center gap-2" >
                            <i class="fa-solid" :class=" data.Icon"></i> {{ data.Name }}
                        </span>
                    </td>

                    <td class="px-6 py-4 font-medium" >
                        <button
                            @click="$emit('toggle', data)"
                            :class="data.CanBeReopened ? 'bg-green-500' : 'bg-red-500'"
                           class=" cursor-pointer relative inline-flex h-6 w-11 items-center rounded-full transition-colors duration-200 focus:outline-none"
                        > 
                         <span
                            :class="data.CanBeReopened ? 'translate-x-6' : 'translate-x-1'"
                            class="inline-flex h-4 w-4 transform items-center justify-center rounded-full bg-white transition-transform duration-200"
                         >
                            <i v-if="data.CanBeReopened" class="fa-solid fa-check text-[10px] text-green-600"></i>
                            <i v-else class="fa-solid fa-xmark text-[10px] text-gray-400"></i>
                            </span>
                        </button>
                    </td>
                    <td class="px-6 py-4 text-sm text-gray-600">{{ data.Description }}</td>
                    <td class="px-6 py-4 text-right space-x-2">
                        
                        <button @click="$emit('edit', data)" class=" cursor-pointer text-gray-400 hover:text-blue-600"><i class="fa-solid fa-pen"></i></button>
                        <button @click="$emit('delete', data.ID, data.Name)" class="cursor-pointer text-gray-400 hover:text-red-600"><i class="fa-solid fa-trash"></i></button>
                    </td>
                </tr>
            </tbody>
        </table>
        
    </div>
</template>
<script setup>
    // สร้าง Props หรือ Emits ถ้าจำเป็น
    defineProps({
        // ตัวอย่าง Props สำหรับรายการสถานะ
        priorities: {  
            type: Array, // ประเภทข้อมูลเป็น Array
            required: true // กำหนดให้เป็น Props ที่จำเป็นต้องมี
        },
        // isLoading prop สำหรับแสดงสถานะการโหลด
        isLoading: {
            type: Boolean,
            default: false
        }
    })
    // ส่ง Events กลับไปยังพาเรนต์คอมโพเนนต์ถ้าจำเป็น
    defineEmits([
        'edit',
        'delete',
        'toggle'
    ])
</script> 