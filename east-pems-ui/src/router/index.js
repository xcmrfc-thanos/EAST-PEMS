import { createWebHashHistory, createRouter, createWebHistory } from 'vue-router';
import Layout from '../layout/index.vue';
import { useUserStore } from '../store/userInfo';
import { usePermissionStore } from '../store/permission';
import Watermark from '@/utils/watermark.js';

const routes = [
  {
    path: '/',
    name: '/',
    redirect: '/project-dashboard',
    component: Layout,
    children: [
      {
        path: '/project-dashboard',
        name: 'project-dashboard',
        component: () => import('../views/project/dashboard/index.vue'),
        meta: {
          title: '工程看板',
        },
      },
      {
        path: '/project-archive',
        name: 'project-archive',
        component: () => import('../views/project/project/index.vue'),
        meta: {
          title: '工程档案',
        },
      },
      {
        path: '/project-contract',
        name: 'project-contract',
        component: () => import('../views/project/contract/index.vue'),
        meta: {
          title: '合同管理',
        },
      },
      {
        path: '/project-payment',
        name: 'project-payment',
        component: () => import('../views/project/payment/index.vue'),
        meta: {
          title: '支付记录',
        },
      },
      {
        path: '/project-audit',
        name: 'project-audit',
        component: () => import('../views/project/audit/index.vue'),
        meta: {
          title: '工程审计',
        },
      },
      {
        path: '/project-attachments',
        name: 'project-attachments',
        component: () => import('../views/project/attachment/index.vue'),
        meta: {
          title: '资料附件',
        },
      },
      {
        path: '/profile',
        name: 'profile',
        component: () => import('../views/profile/index.vue'),
        meta: {
          title: '个人设置',
        },
      },
      {
        path: '/403',
        name: '403',
        component: () => import('../views/error-page/403.vue'),
        meta: {
          title: '找不到页面',
        },
      },
      {
        hide: true,
        path: '/:catchAll(.*)',
        component: () => import('../views/error-page/404.vue'),
        meta: {
          title: '找不到页面',
        },
      },
      {
        path: '/500',
        name: '500',
        component: () => import('../views/error-page/500.vue'),
        meta: {
          title: '找不到页面',
        },
      },
    ]
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('../views/login/index.vue'),
  },
];

const router = createRouter({
  // createWebHashHistory URL 带井号
  // createWebHistory URL 去井号
  history: createWebHistory(),
  routes: routes,
});

// beforeEach router
router.beforeEach(async (to, from, next) => {
  const store = useUserStore();
  const permissionStore = usePermissionStore();

  // 获取系统配置信息
  if (!store.sysConfig){
    await store.getSysConfig();
  }

  if (!store.token && to.name !== 'login') {
    next({ name: 'login' });
  } else {
    // 判断权限有无获取
    if (store.token && !store.roles) {
      try {
        await store.getUserInfo();
        await permissionStore.getMenuRole();
        permissionStore.addRouters.forEach((route) => {
          router.addRoute('/', route);
        });
        // 如果 addRoute 并未完成，路由守卫会一层一层执行，直到 addRoute 完成并找到对应路由
        next({ ...to, replace: true });
      } catch {
        store.userLogout();
        next({ name: 'login' });
      }
    } else {
      next();
    }
  }
});

// afterEach Router
router.afterEach((to) => {
  const store = useUserStore();
  const appName = store.sysConfig?.sys_app_name || '工程管理系统';

  // 修改网页标题
  if (to.name !== 'login') {
    document.title = `${to.meta.title} - ${appName}`;
  } else {
    document.title = appName;
  }
});
export default router;
