import { defineStore } from 'pinia';
import { storage } from '@/utils/storage';
import { getInfo } from '@/api/admin/sys-user';
import { getAppConfig } from '@/api/admin/login';

export const useUserStore = defineStore('user', {
  state: () => {
    return {
      token: storage.getItem('token') || null,
      uid: storage.getItem('uid') || null,
      sysConfig: null,
      userInfo: null,
    }
  },
  getters: {
    roles: (state) => state?.userInfo?.roles,
  },
  actions: {
    setToken(token) {
      this.token = token;
      // Akiraka 20230504 设置缓存 token
      storage.setItem('token', token);
    },
    /**
     * 获取当前登录用户信息
     */
    async getUserInfo() {
      const res = await getInfo();
      if (!res || res.code !== 200 || !res.data) {
        this.userLogout();
        throw new Error(res?.msg || '获取用户信息失败');
      }
      const { data } = res;
      storage.setItem('uid', data.userId);
      this.userInfo = data;
    },
    async getSysConfig() {
      const sysConfig = storage.getItem('sysConfig');
      try {
        const { data, code } = await getAppConfig();
        if (code === 200 && data) {
          storage.setItem('sysConfig', data);
          this.sysConfig = data;
          return;
        }
      } catch (err) {
        console.error(err);
      }

      if (sysConfig) {
        this.sysConfig = sysConfig;
      }
    },
    /**
     * 退出登录并清除本地缓存
     */
    userLogout() {
      this.token = null;
      this.uid = null;
      this.userInfo = null;
      storage.removeItem('token');
      storage.removeItem('uid');
    }
  }
})
