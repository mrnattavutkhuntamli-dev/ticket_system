<script setup>
import axios from 'axios';
import swal from 'sweetalert';
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import apiBaseUrl from "@/composables/getServerApi"

const apiUrl = apiBaseUrl()
const router = useRouter();

// 1. Data State
const LoginForm = ref({
    email: "",
    password: "",
    remember: false
});

const isPasswordVisible = ref(false);
const isLoading = ref(false);
const errors = ref({
    email: null,
    password: null
});

// 2. Logic การตรวจสอบ (Validation)
const validateEmail = () => {
    const email = LoginForm.value.email;
    if (!email) {
        errors.value.email = 'Email is required.';
    } else if (!/^\S+@\S+\.\S+$/.test(email)) {
        errors.value.email = 'Please enter a valid email address.';
    } else {
        errors.value.email = null;
    }
};

const validatePassword = () => {
    const password = LoginForm.value.password;
    if (!password) {
        errors.value.password = 'Password is required.';
    } else if (password.length < 6) {
        errors.value.password = 'Must be at least 6 characters.';
    } else {
        errors.value.password = null;
    }
};

const isFormValid = computed(() => {
    return !errors.value.email && 
           !errors.value.password && 
           LoginForm.value.email !== '' && 
           LoginForm.value.password !== '';
});

// 3. Logic ส่งฟอร์ม
const onSubmit = async () => {
    validateEmail();
    validatePassword();

    if (!isFormValid.value || isLoading.value) return;

    isLoading.value = true;
    
    try {
        const response = await axios.post(`${apiUrl}/auth`, {
            email: LoginForm.value.email,
            password: LoginForm.value.password
        });

        if (response.status === 200) {
            const res = response.data;
            
            if (!res.is_active) {
                swal("Access Denied", "บัญชีนี้ถูกระงับการใช้งาน", "warning");
                return;
            }

            const sessionUserLogin = {
                user_id: res.user_id,
                role: res.role,
                token: res.token
            };
            sessionStorage.setItem("userLogin", JSON.stringify(sessionUserLogin));

            const routes = {
                admin: '/admin/dashboard',
                user: '/user/dashboard',
                officer: '/officer/dashboard'
            };

            const redirectPath = routes[res.role];
            
            if (redirectPath) {
                swal("Success", "เข้าสู่ระบบสำเร็จ", "success");
                router.push(redirectPath);
            } else {
                swal("Error", "คุณยังไม่ได้ถูกกำหนดสิทธิ์เข้าใช้งาน", "error");
                sessionStorage.removeItem("userLogin");
            }
        }
    } catch (error) {
        const message = error.response?.data?.message || 'การเข้าสู่ระบบล้มเหลว กรุณาลองใหม่';
        swal("Login Failed", message, "error");
    } finally {
        isLoading.value = false;
    }
};
</script>

<template>
    <div class="min-h-screen bg-gradient-to-br from-slate-100 to-slate-200 flex flex-col justify-center items-center p-4">
        <div class="w-full max-w-md">
            <div class="bg-white rounded-3xl shadow-2xl shadow-slate-300/50 overflow-hidden border border-white">
                
                <div class="bg-slate-900 pt-10 pb-8 px-8 text-center relative">
                    <div class="absolute inset-0 opacity-10 bg-[url('https://www.transparenttextures.com/patterns/carbon-fibre.png')]"></div>
                    <div class="relative z-10">
                        <div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-blue-600 shadow-lg shadow-blue-500/30 mb-4 rotate-3 transform hover:rotate-0 transition-transform duration-300">
                            <i class="fa-solid fa-headset text-3xl text-white"></i>
                        </div>
                        <h1 class="text-3xl font-extrabold text-white tracking-tight">Help<span class="text-blue-500">Desk</span></h1>
                        <p class="text-slate-400 text-sm mt-2 font-medium">ยินดีต้อนรับเข้าสู่ระบบจัดการงานซ่อม</p>
                    </div>
                </div>

                <div class="p-8 md:p-10">
                    <form @submit.prevent="onSubmit" class="space-y-5">
                        <div>
                            <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest mb-2 ml-1">Email Address</label>
                            <div class="relative group">
                                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none transition-colors duration-200 group-focus-within:text-blue-600">
                                    <i class="fa-regular fa-envelope text-gray-400 group-focus-within:text-blue-500"></i>
                                </div>
                                <input 
                                    v-model="LoginForm.email" 
                                    @blur="validateEmail"
                                    type="email" 
                                    class="block w-full pl-11 pr-4 py-3 bg-slate-50 border-2 rounded-2xl text-sm transition-all duration-200 focus:bg-white focus:outline-none focus:ring-4 focus:ring-blue-500/10 outline-none"
                                    :class="errors.email ? 'border-red-100 focus:border-red-500' : 'border-slate-100 focus:border-blue-500'"
                                    placeholder="name@company.com">
                            </div>
                            <p v-if="errors.email" class="mt-1.5 text-xs text-red-500 font-medium ml-1">{{ errors.email }}</p>
                        </div>

                        <div>
                            <div class="flex justify-between items-center mb-2">
                                <label class="block text-xs font-bold text-slate-500 uppercase tracking-widest ml-1">Password</label>
                                <a href="#" class="text-xs text-blue-600 hover:text-blue-700 font-bold transition-colors">ลืมรหัสผ่าน?</a>
                            </div>
                            <div class="relative group">
                                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none transition-colors duration-200 group-focus-within:text-blue-600">
                                    <i class="fa-solid fa-lock text-gray-400 group-focus-within:text-blue-500"></i>
                                </div>
                                <input 
                                    v-model="LoginForm.password" 
                                    @blur="validatePassword"
                                    :type="isPasswordVisible ? 'text' : 'password'"
                                    class="block w-full pl-11 pr-12 py-3 bg-slate-50 border-2 rounded-2xl text-sm transition-all duration-200 focus:bg-white focus:outline-none focus:ring-4 focus:ring-blue-500/10 outline-none"
                                    :class="errors.password ? 'border-red-100 focus:border-red-500' : 'border-slate-100 focus:border-blue-500'"
                                    placeholder="••••••••">
                                <button type="button" @click="isPasswordVisible = !isPasswordVisible"
                                    class="absolute inset-y-0 right-0 pr-4 flex items-center text-slate-400 hover:text-slate-600 transition-colors">
                                    <i class="fa-solid" :class="isPasswordVisible ? 'fa-eye-slash' : 'fa-eye'"></i>
                                </button>
                            </div>
                            <p v-if="errors.password" class="mt-1.5 text-xs text-red-500 font-medium ml-1">{{ errors.password }}</p>
                        </div>

                        <div class="flex items-center ml-1">
                            <input id="remember-me" v-model="LoginForm.remember" type="checkbox"
                                class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-slate-300 rounded-md cursor-pointer">
                            <label for="remember-me" class="ml-2 block text-sm text-slate-600 font-medium cursor-pointer select-none hover:text-slate-800 transition-colors">จำการเข้าใช้งาน</label>
                        </div>

                        <button type="submit" :disabled="isLoading || !isFormValid"
                            class="w-full relative flex justify-center items-center py-3.5 px-4 rounded-2xl text-sm font-bold text-white bg-slate-900 hover:bg-blue-600 focus:ring-4 focus:ring-blue-500/20 transition-all duration-300 transform active:scale-[0.98] disabled:bg-slate-200 disabled:text-slate-400 disabled:cursor-not-allowed shadow-xl shadow-slate-200">
                            
                            <span v-if="!isLoading" class="flex items-center">
                                เข้าสู่ระบบ <i class="fa-solid fa-arrow-right ml-2 text-xs"></i>
                            </span>
                            
                            <div v-else class="flex items-center space-x-2">
                                <div class="w-2 h-2 bg-white rounded-full animate-bounce"></div>
                                <div class="w-2 h-2 bg-white rounded-full animate-bounce [animation-delay:0.2s]"></div>
                                <div class="w-2 h-2 bg-white rounded-full animate-bounce [animation-delay:0.4s]"></div>
                            </div>
                        </button>
                    </form>
                </div>
            </div>

            <div class="mt-8 text-center space-y-4">
                <p class="text-xs text-slate-500 font-medium">
                    &copy; 2025 HelpDesk Pro System. <span class="text-slate-400">All rights reserved.</span>
                </p>
            </div>
        </div>
    </div>
</template>

<style scoped>
/* เพิ่มความสมูทเล็กน้อยให้กับการเด้งของจุด Loading */
.animate-bounce {
    animation: bounce 0.6s infinite alternate;
}
@keyframes bounce {
    from { transform: translateY(0); opacity: 1; }
    to { transform: translateY(-4px); opacity: 0.6; }
}
</style>