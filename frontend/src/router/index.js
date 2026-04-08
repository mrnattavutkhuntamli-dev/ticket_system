import AdminLayout from '@/layouts/AdminLayout.vue'
import UserLayout from '@/layouts/UserLayout.vue'
import OfficerLayout from '@/layouts/OfficerLayout.vue'

import Login from '@/pages/login.vue'
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/', // <<< ปรับปรุง: ใช้ '/'
      name: 'Login', // <<< แก้ไขบัค 2: เพิ่มชื่อ Route
      component: Login,
      meta: {
        title: "เข้าสู่ระบบ | แจ้งซ่อม"
      }
    },

    // admin routes
    {
      path: "/admin",
      component: AdminLayout,
      meta: { requiresAuth: true }, // กำหนดไว้ที่ Parent เลย ลูกๆ จะได้รับสืบทอดไป
      children: [
        {
          path: "dashboard",
          name: "Admindashboard",
          component: () => import("@/pages/admin/dashboard/dashboard.vue"),
          meta: {
            roles: ['admin'],
            title: "หน้าหลัก | แจ้งซ่อม",
            breadcrumb: [{ text: "Main", to: 'dashboard' }, { text: "Dashboard" }]
          }
        },


        // --- กลุ่ม Tickets ---
        {
          path: "tickets",
          meta: { roles: ['admin', 'manager'] }, // กลุ่มนี้ Manager เข้าได้
          children: [
            {
              path: "", // /admin/tickets
              name: "AdminTickets",
              component: () => import("@/pages/admin/tickets/Tickets.vue"),
              meta: { title: "ข้อมูลการแจ้งซ่อม", breadcrumb: [{ text: "Main", to: 'tickets' }, { text: "Tickets" }] }
            },
            {
              path: "form", // /admin/tickets/form
              name: "AdminTicketsForm",
              component: () => import("@/pages/admin/tickets/TicketForm.vue"),
              meta: { title: "แบบฟอร์มการแจ้งซ่อม", breadcrumb: [{ text: "Main", to: './' }, { text: "Form" }] }
            }
          ]
        },

        // --- กลุ่ม Reports ---
        {
          path: "reports",
          meta: { roles: ['admin'] },
          children: [
            { path: "overview", name: "Adminoverview", component: () => import("@/pages/admin/report/Report_overview.vue"), meta: { title: "ภาพรวมรายงาน" } },
            { path: "date-range", name: "Admindate_range", component: () => import("@/pages/admin/report/Report_date_range.vue"), meta: { title: "รายงานตามช่วงวันที่" } },
            { path: "month", name: "Admindate_report_month", component: () => import("@/pages/admin/report/Report_month.vue"), meta: { title: "รายงานรายเดือน" } },
            { path: "year", name: "Admindate_report_year", component: () => import("@/pages/admin/report/Report_year.vue"), meta: { title: "รายงานรายปี" } }
          ]
        },

        // --- กลุ่ม System Settings (Master Data) ---
        {
          path: "system",
          meta: { roles: ['admin'] },
          children: [
            { 
              path: "users",
              name: "Admindate_user_list",
              component: () => import("@/pages/admin/user/Users.vue"),
              meta: {
                title: 'จัดการผู้ใช้',
                breadcrumb: [{ text: "system", to: 'users' }, { text: "users" }]
              }
           },
            { 
              path: "departments",
              name: "Admindate_manage_departments",
              component: () => import("@/pages/admin/departments/Departments.vue"), 
              meta: { 
                title: 'จัดการแผนก',
                breadcrumb: [{ text: "system", to: 'departments' }, { text: "departments" }]
              }
            },
            { path: "categories", name: "Admindate_manage_categories", component: () => import("@/pages/admin/categories/Categories.vue"), meta: { title: 'จัดการหมวดหมู่', breadcrumb: [{ text: "system", to: 'categories' }, { text: "categories" }] } },
            { path: "priorities", name: "Admindate_manage_priorities", component: () => import("@/pages/admin/priorities/Priorities.vue"), meta: { title: 'จัดการระดับความสำคัญ', breadcrumb: [{ text: "system", to: 'priorities' }, { text: "priorities" }] } },
            { path: "status", name: "Admindate_helpdesk_status_settings", component: () => import("@/pages/admin/status/Status.vue"), meta: { title: 'จัดการสถานะ', breadcrumb: [{ text: "system", to: 'status' }, { text: "status" }] } }
          ]
        },

        // --- อื่นๆ ---
        {
          path: "setting",
          name: "Admindate_setting",
          component: () => import("@/pages/admin/settings/Settings.vue"),
          meta: { roles: ['admin'], title: 'ตั้งค่าระบบ' }
        },
        {
          path: "profile",
          name: "Admindate_profile",
          component: () => import("@/pages/admin/profile/Profile.vue"),
          meta: { roles: ['admin'], title: 'โปรไฟล์' }
        }
      ]
    },

    {
      path:"/user",
      component:UserLayout,
      meta:{requiresAuth:true},
      children:[

        {
          path:"profile",
          name:"UserProfile",
          component:() => import("@/pages/users/profile/Profile.vue")
        },
        {
          path:"dashboard",
          name:"Userdashboard",
          component: () => import("@/pages/users/dashboard/dashboard.vue"),
          meta:{
            roles:['user'],
            title:"หน้าหลักผู้ใช้ | แจ้งซ่อม",
            breadcrumb:[{text:"Main", to:'dashboard'},{text:"Dashboard"}]
          },
        },

        {
          path:"tickets",
          name:"UserTickets",
          component: () => import("@/pages/users/u_tickets/tickets.vue"),
          meta:{
            roles:['user'],
            title:"ข้อมูลการแจ้งซ่อมผู้ใช้ | แจ้งซ่อม",
            breadcrumb:[{text:"Main", to:'tickets'},{text:"Tickets"}]
          },
        }
      ]
    },

     {
      path:"/officer",
      component:OfficerLayout,
      meta:{requiresAuth:true},
      children:[

        {
          path:"profile",
          name:"officerProfile",
          component:() => import("@/pages/officer/profile/Profile.vue")
        },
        {
          path:"dashboard",
          name:"officerdashboard",
          component: () => import("@/pages/officer/dashboard/dashboard.vue"),
          meta:{
            roles:['officer'],
            title:"หน้าหลักผู้ใช้ | แจ้งซ่อม",
            breadcrumb:[{text:"Main", to:'dashboard'},{text:"Dashboard"}]
          },
        },

        {
          path:"tickets",
          name:"officerTickets",
          component: () => import("@/pages/officer/tickets/tickets.vue"),
          meta:{
            roles:['officer'],
            title:"ข้อมูลการแจ้งซ่อมผู้ใช้ | แจ้งซ่อม",
            breadcrumb:[{text:"Main", to:'tickets'},{text:"Tickets"}]
          },
        }
      ]
    }

  ],
})

router.beforeEach((to, from, next) => {
  const userJson = sessionStorage.getItem("userLogin")
  const user = userJson ? JSON.parse(userJson) : null

  const requiresAuth = to.matched.some(record => record.meta.requiresAuth);
  // requiredRoles ถูกดึงมาจาก to.meta.roles สำหรับ child route (ถูกต้องแล้ว)
  const requiredRoles = to.meta.roles;

  if (requiresAuth) {
    // A. ถ้าหน้านั้นต้องการการ Login
    if (!user) {
      // ถ้าไม่มี user session -> Redirect ไปหน้า Login
      console.log("Access Denied: Not logged in.")
      next({ name: 'Login' });
    } else {
      // B. ถ้า Login แล้ว แต่ต้องตรวจสอบ Role
      if (requiredRoles && requiredRoles.length > 0) {
        // ตรวจสอบว่า role ของ user อยู่ใน list ที่อนุญาตหรือไม่
        if (requiredRoles.includes(user.role)) {
          // มีสิทธิ์ -> ไปต่อ
          next();
        } else {
          // *** แก้ไขบัค 3: ป้องกัน Infinite Loop ***
          // หากไม่มีสิทธิ์ ให้ Redirect ไปที่หน้า Login/Root Path 
          // เพื่อป้องกันการวนซ้ำใน Guard ของ Admin Dashboard
          console.log(`Access Denied: Role "${user.role}" not permitted.`);
          next({ name: 'Login' });
        }
      } else {
        // ต้องการ Login แต่ไม่มีการกำหนด role ชัดเจน (อนุญาตให้เข้าถึง)
        next();
      }
    }
  } else {
    // C. ถ้าหน้านั้นไม่ต้องการ Login (เช่น หน้า Login)
    if (user && to.name === 'Login') {
      // ถ้า Login แล้ว แต่พยายามเข้าหน้า Login -> Redirect ไป Dashboard
      next({ name: 'Admindashboard' }); // ใช้ name ที่ถูกต้อง
    } else {
      // ไม่ต้องการ Login -> ไปต่อ
      next();
    }
  }
})

// กำหนดการตั้งค่า title แต่ละหน้า
router.afterEach((to, from) => {
  if (to.meta.title) {
    document.title = to.meta.title
  } else {
    document.title = 'แจ้งซ่อม';
  }
})
export default router