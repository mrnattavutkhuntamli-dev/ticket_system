// tailwind.config.js
/** @type {import('tailwindcss').Config} */
export default {
  // *V4:* กำหนด content เพื่อให้ Tailwind สแกนหา class ที่ใช้
  content: [
    './index.html',
    './src/**/*.{vue,js,ts,jsx,tsx}',
  ],
  theme: {
    extend: {
      fontFamily: {
        // กำหนด Font Family หลัก
        sans: ['Inter', 'Sarabun', 'sans-serif'],
      },
    },
  },
  // Plugins (ถ้ามี)
  plugins: [],
}