import axios from 'axios';
import { Message } from '@arco-design/web-vue';
import { useUserStore } from '../store/userInfo';

/**
 * 鉴权失效时清除登录态并跳转登录页
 */
const handleUnauthorized = (msg) => {
  const store = useUserStore();
  Message.error({
    content: msg || 'Token 已过期, 请重新登陆',
    duration: 3000,
  });
  store.userLogout();
  import('../router').then((m) => m.default.push('/login'));
};

// create an axios instance
const service = axios.create({
  baseURL: import.meta.env.VITE_APP_BASE_URL,
  timeout: 8000,
});

// request interceptor
service.interceptors.request.use(
  (config) => {
    // Store 必须在拦截器内部导入，在外部导入会显示 Pinia 未初始化
    const store = useUserStore();
    // 设置请求头部 Authorization
    if (store.token) {
      config.headers['Authorization'] = 'Bearer ' + store.token;
      if (!(config.data instanceof FormData)) {
        config.headers['Content-Type'] = 'application/json';
      }
    }
    return config;
  },
  (error) => {
    console.error(error);
    return Promise.reject(error);
  }
);

// response interceptor
service.interceptors.response.use(
  (response) => {
    const res = response.data;
    // 后端鉴权失败仍返回 HTTP 200，需在 body.code 中判断
    if (res?.code === 401) {
      handleUnauthorized(res.msg);
      return Promise.reject(new Error(res.msg || 'Unauthorized'));
    }
    return res;
  },
  (error) => {
    const data = error.response?.data;
    const code = data?.code;
    const msg = data?.msg || error.message;
    if (code === 401) {
      handleUnauthorized(msg);
      return Promise.reject(new Error(msg));
    }
    Message.error({
      content: msg,
      duration: 3000,
    });
    return Promise.reject(msg);
  }
);

export default service;
