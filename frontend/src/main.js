
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './style.css'; // ตรวจสอบว่าบรรทัดนี้มีอยู่
// import VueApexCharts from "vue3-apexcharts"; // 1. import ตัว plugin
const app = createApp(App)

app.use(router)
// app.use(VueApexCharts);
app.mount('#app')
