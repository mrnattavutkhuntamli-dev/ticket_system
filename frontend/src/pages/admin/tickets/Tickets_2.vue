
<template>
      <div class="flex-1 overflow-auto p-8">
        <div class="max-w-7xl mx-auto">
            <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
                <div>
                    <h2 class="text-2xl font-bold text-gray-900">Tickets Management</h2>
                    <p class="text-sm text-gray-500 mt-1">รายการแจ้งซ่อมทั้งหมดในระบบ</p>
                </div>

                <div class="flex gap-3 w-full md:w-auto">
                    <div class="relative w-full md:w-64">
                        <input type="text" placeholder="Search..."
                            class="w-full pl-9 pr-4 py-2 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-blue-500 focus:border-blue-500">
                        <i class="fa-solid fa-magnifying-glass absolute left-3 top-2.5 text-gray-400 text-xs"></i>
                    </div>

                    <a href="create_ticket.html"
                        class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm flex items-center gap-2 whitespace-nowrap transition">
                        <i class="fa-solid fa-plus"></i> New Ticket
                    </a>
                </div>
            </div>

            <div class="flex space-x-1 bg-white p-1 rounded-lg border border-gray-200 shadow-sm mb-6 w-fit">
                <button class="px-4 py-1.5 text-sm font-medium text-blue-700 bg-blue-50 rounded-md">All</button>
                <button
                    class="px-4 py-1.5 text-sm font-medium text-gray-500 hover:text-gray-700 hover:bg-gray-50 rounded-md">Open</button>
                <button
                    class="px-4 py-1.5 text-sm font-medium text-gray-500 hover:text-gray-700 hover:bg-gray-50 rounded-md">In
                    Progress</button>
                <button
                    class="px-4 py-1.5 text-sm font-medium text-gray-500 hover:text-gray-700 hover:bg-gray-50 rounded-md">Resolved</button>
            </div>

            <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
                <div class="overflow-x-auto">
                    <table class="w-full text-left">
                        <thead
                            class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-gray-500 uppercase tracking-wider">
                            <tr>
                                <th class="px-6 py-4 w-24">ID</th>
                                <th class="px-6 py-4">Subject (Title)</th>
                                <th class="px-6 py-4">Requester</th>
                                <th class="px-6 py-4">Priority</th>
                                <th class="px-6 py-4">Status</th>
                                <th class="px-6 py-4">Assigned To</th>
                                <th class="px-6 py-4 text-right">Date</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-100">

                            <tr class="hover:bg-gray-50 transition cursor-pointer">
                                <td class="px-6 py-4 text-gray-500 font-mono text-xs">#2025001</td>
                                <td class="px-6 py-4">
                                    <div class="text-sm font-medium text-gray-900">คอมพิวเตอร์เปิดไม่ติด หน้าจอฟ้า
                                    </div>
                                    <div class="text-xs text-gray-500 flex items-center gap-2 mt-1">
                                        <i class="fa-solid fa-laptop"></i> Hardware
                                        <span class="text-gray-300">|</span>
                                        <i class="fa-solid fa-paperclip"></i> 2 files
                                    </div>
                                </td>
                                <td class="px-6 py-4">
                                    <div class="flex items-center gap-2">
                                        <div
                                            class="w-6 h-6 rounded-full bg-indigo-100 text-indigo-600 text-xs font-bold flex items-center justify-center">
                                            S</div>
                                        <span class="text-sm text-gray-700">Somchai</span>
                                    </div>
                                </td>
                                <td class="px-6 py-4">
                                    <span
                                        class="inline-flex items-center gap-1.5 px-2 py-1 rounded text-xs font-medium bg-red-50 text-red-700 border border-red-100">
                                        <i class="fa-solid fa-fire"></i> High
                                    </span>
                                </td>
                                <td class="px-6 py-4">
                                    <span
                                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                                        In Progress
                                    </span>
                                </td>
                                <td class="px-6 py-4">
                                    <span class="text-sm text-gray-600">Admin User</span>
                                </td>
                                <td class="px-6 py-4 text-right text-xs text-gray-500">2h ago</td>
                            </tr>

                            <tr class="hover:bg-gray-50 transition cursor-pointer">
                                <td class="px-6 py-4 text-gray-500 font-mono text-xs">#2025002</td>
                                <td class="px-6 py-4">
                                    <div class="text-sm font-medium text-gray-900">ขอติดตั้งโปรแกรม Photoshop</div>
                                    <div class="text-xs text-gray-500 flex items-center gap-2 mt-1">
                                        <i class="fa-brands fa-windows"></i> Software
                                    </div>
                                </td>
                                <td class="px-6 py-4">
                                    <div class="flex items-center gap-2">
                                        <div
                                            class="w-6 h-6 rounded-full bg-pink-100 text-pink-600 text-xs font-bold flex items-center justify-center">
                                            M</div>
                                        <span class="text-sm text-gray-700">Maneerat</span>
                                    </div>
                                </td>
                                <td class="px-6 py-4">
                                    <span
                                        class="inline-flex items-center gap-1.5 px-2 py-1 rounded text-xs font-medium bg-orange-50 text-orange-700 border border-orange-100">
                                        <i class="fa-solid fa-angles-up"></i> Medium
                                    </span>
                                </td>
                                <td class="px-6 py-4">
                                    <span
                                        class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 border border-gray-200">
                                        Open
                                    </span>
                                </td>
                                <td class="px-6 py-4">
                                    <span class="text-xs text-gray-400 italic">Unassigned</span>
                                </td>
                                <td class="px-6 py-4 text-right text-xs text-gray-500">1d ago</td>
                            </tr>

                        </tbody>
                    </table>
                </div>

                <div
                    class="px-6 py-3 bg-gray-50 border-t border-gray-200 text-xs text-gray-500 flex justify-between items-center">
                    <span>Showing 1 to 2 of 15 entries</span>
                    <div class="flex gap-1">
                        <button
                            class="px-2 py-1 border border-gray-300 rounded text-xs bg-white hover:bg-gray-50">Prev</button>
                        <button
                            class="px-2 py-1 border border-gray-300 rounded text-xs bg-blue-600 text-white">1</button>
                        <button
                            class="px-2 py-1 border border-gray-300 rounded text-xs bg-white hover:bg-gray-50">2</button>
                        <button
                            class="px-2 py-1 border border-gray-300 rounded text-xs bg-white hover:bg-gray-50">Next</button>
                    </div>
                </div>
            </div>

        </div>
    </div>
    <div id="modal" class="hidden fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog"
        aria-modal="true">
        <div class="flex items-end justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
            <div class="fixed inset-0 bg-gray-900 bg-opacity-75 transition-opacity" aria-hidden="true"
                onclick="document.getElementById('modal').classList.add('hidden')"></div>
            <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

            <div
                class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-lg sm:w-full">
                <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
                    <div class="sm:flex sm:items-start">
                        <div
                            class="mx-auto shrink-0 flex items-center justify-center h-12 w-12 rounded-full bg-blue-100 sm:mx-0 sm:h-10 sm:w-10">
                            <i class="fa-solid fa-tag text-blue-600"></i>
                        </div>
                        <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left w-full">
                            <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">Create New Status
                            </h3>
                            <div class="mt-4 space-y-4">
                                <div>
                                    <label class="block text-sm font-medium text-gray-700">Status Name</label>
                                    <input type="text"
                                        class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                                        placeholder="e.g. Pending Vendor">
                                </div>

                                <div>
                                    <label class="block text-sm font-medium text-gray-700">Description
                                        (Optional)</label>
                                    <textarea
                                        class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                                        rows="2" placeholder="อธิบายความหมายของสถานะนี้..."></textarea>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
                <div class="bg-gray-50 px-4 py-3 sm:px-6 sm:flex sm:flex-row-reverse">
                    <button type="button"
                        class="w-full inline-flex justify-center rounded-md border border-transparent shadow-sm px-4 py-2 bg-blue-600 text-base font-medium text-white hover:bg-blue-700 focus:outline-none sm:ml-3 sm:w-auto sm:text-sm"
                        onclick="document.getElementById('modal').classList.add('hidden')">
                        Save Status
                    </button>
                    <button type="button"
                        class="mt-3 w-full inline-flex justify-center rounded-md border border-gray-300 shadow-sm px-4 py-2 bg-white text-base font-medium text-gray-700 hover:bg-gray-50 focus:outline-none sm:mt-0 sm:ml-3 sm:w-auto sm:text-sm"
                        onclick="document.getElementById('modal').classList.add('hidden')">
                        Cancel
                    </button>
                </div>
            </div>
        </div>
    </div>
</template>
