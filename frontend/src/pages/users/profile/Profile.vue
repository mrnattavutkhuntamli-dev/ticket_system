<template>
    <div class="max-w-5xl mx-auto">
        <h2 class="text-2xl font-bold text-gray-900 mb-6">Manage Profile</h2>

        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div class="md:col-span-1">
                <div
                    class="bg-white rounded-xl shadow-sm border border-gray-200 p-6 flex flex-col items-center text-center">
                    <div class="relative group cursor-pointer mb-4">
                        <div
                            class="w-32 h-32 rounded-full bg-blue-100 flex items-center justify-center text-blue-600 text-4xl font-bold border-4 border-white shadow-md overflow-hidden">
                            <span>AU</span>
                        </div>
                        <div
                            class="absolute inset-0 bg-black bg-opacity-40 rounded-full flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
                            <i class="fa-solid fa-camera text-white text-xl"></i>
                        </div>
                    </div>
                    <h3 class="text-lg font-bold text-gray-900">Admin User</h3>
                    <p class="text-sm text-gray-500">System Administrator</p>
                    <div class="mt-4 w-full border-t border-gray-100 pt-4 text-left space-y-3">
                        <div><label class="text-xs font-semibold text-gray-400 uppercase">Department</label>
                            <p class="text-sm font-medium text-gray-700 flex items-center gap-2"><i
                                    class="fa-solid fa-building text-gray-400"></i> IT Support</p>
                        </div>
                        <div><label class="text-xs font-semibold text-gray-400 uppercase">Email</label>
                            <p class="text-sm font-medium text-gray-700 flex items-center gap-2"><i
                                    class="fa-solid fa-envelope text-gray-400"></i> admin@helpdesk.com</p>
                        </div>
                        <div><label class="text-xs font-semibold text-gray-400 uppercase">Joined</label>
                            <p class="text-sm font-medium text-gray-700 flex items-center gap-2"><i
                                    class="fa-solid fa-calendar-day text-gray-400"></i> Jan 12, 2024</p>
                        </div>
                    </div>
                </div>
            </div>

            <div class="md:col-span-2 space-y-6">
                <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
                        <h3 class="font-bold text-gray-900">General Information</h3>
                    </div>
                    <div class="p-6">
                        <form action="#" method="POST">
                            <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6">
                                <div>
                                    <label class="block text-sm font-medium text-gray-700 mb-1">Full Name</label>
                                    <input type="text" value="Admin User"
                                        class="w-full border-gray-300 rounded-lg px-3 py-2 text-sm focus:ring-blue-500 focus:border-blue-500 border">
                                </div>
                                <div>
                                    <label class="block text-sm font-medium text-gray-700 mb-1">Phone Number</label>
                                    <input type="text" value="081-999-9999"
                                        class="w-full border-gray-300 rounded-lg px-3 py-2 text-sm focus:ring-blue-500 focus:border-blue-500 border">
                                </div>
                                <div class="md:col-span-2">
                                    <label class="block text-sm font-medium text-gray-700 mb-1">Email Address (Read
                                        only)</label>
                                    <input type="email" value="admin@helpdesk.com" disabled
                                        class="w-full border-gray-300 rounded-lg px-3 py-2 text-sm bg-gray-100 text-gray-500 cursor-not-allowed border">
                                </div>
                            </div>
                            <div class="flex justify-end">
                                <button type="submit"
                                    class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium shadow-sm transition">Save
                                    Info</button>
                            </div>
                        </form>
                    </div>
                </div>

                <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
                    <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
                        <h3 class="font-bold text-gray-900">Security</h3>
                    </div>
                    <div class="p-6">
                        <form action="#" method="POST">
                            <div class="space-y-4 mb-6">

                                <div>
                                    <label class="block text-sm font-medium text-gray-700 mb-1">Current Password</label>
                                    <div class="relative">
                                        <input type="password" id="current_password"
                                            class="w-full border-gray-300 rounded-lg pl-3 pr-10 py-2 text-sm focus:ring-blue-500 focus:border-blue-500 border"
                                            placeholder="Enter current password">
                                        <button type="button" onclick="togglePassword('current_password', this)"
                                            class="absolute inset-y-0 right-0 pr-3 flex items-center text-gray-400 hover:text-gray-600 focus:outline-none">
                                            <i class="fa-solid fa-eye"></i>
                                        </button>
                                    </div>
                                </div>

                                <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    <div>
                                        <label class="block text-sm font-medium text-gray-700 mb-1">New Password</label>
                                        <div class="relative">
                                            <input type="password" id="new_password"
                                                class="w-full border-gray-300 rounded-lg pl-3 pr-10 py-2 text-sm focus:ring-blue-500 focus:border-blue-500 border"
                                                placeholder="Min 8 characters">
                                            <button type="button" onclick="togglePassword('new_password', this)"
                                                class="absolute inset-y-0 right-0 pr-3 flex items-center text-gray-400 hover:text-gray-600 focus:outline-none">
                                                <i class="fa-solid fa-eye"></i>
                                            </button>
                                        </div>
                                    </div>
                                    <div>
                                        <label class="block text-sm font-medium text-gray-700 mb-1">Confirm New
                                            Password</label>
                                        <div class="relative">
                                            <input type="password" id="confirm_password"
                                                class="w-full border-gray-300 rounded-lg pl-3 pr-10 py-2 text-sm focus:ring-blue-500 focus:border-blue-500 border"
                                                placeholder="Re-enter new password">
                                            <button type="button" onclick="togglePassword('confirm_password', this)"
                                                class="absolute inset-y-0 right-0 pr-3 flex items-center text-gray-400 hover:text-gray-600 focus:outline-none">
                                                <i class="fa-solid fa-eye"></i>
                                            </button>
                                        </div>
                                    </div>
                                </div>
                            </div>
                            <div class="flex justify-end">
                                <button type="submit"
                                    class="bg-white border border-gray-300 text-gray-700 hover:bg-gray-50 px-4 py-2 rounded-lg text-sm font-medium shadow-sm transition">Change
                                    Password</button>
                            </div>
                        </form>
                    </div>
                </div>

            </div>
        </div>
    </div>
</template>