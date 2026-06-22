import { defineStore } from 'pinia';
import { ref } from 'vue';
import { sessionStorage } from '@/utils/storage';

/**
 * 从路由对象提取可序列化的标签数据，避免 Vue 响应式循环引用
 */
function normalizeView(view) {
    const title = view.meta?.title || 'no-name';
    return {
        path: view.path,
        name: view.name,
        title,
        meta: { title },
    };
}

/**
 * 将标签列表持久化到 sessionStorage
 */
function persistVisitedViews(views) {
    sessionStorage.setItem('tagList', views.map(normalizeView));
}

export const useTagViewStore = defineStore('tagView', () => {
    const stored = sessionStorage.getItem('tagList');
    const visitedViews = ref(Array.isArray(stored) ? stored.map(normalizeView) : []);
    const cachedViews = ref([]);

    function addVisitedViews(view) {
        // Akiraka 20240228 限制标签数量
        if (visitedViews.value.length >= 20) {
          visitedViews.value.splice(0,1)
        }

        const title = view.meta?.title || 'no-name';
        if (visitedViews.value.some(v => v.path === view.path || v.meta.title === title)) return;

        visitedViews.value.push(normalizeView(view));
        persistVisitedViews(visitedViews.value);
    }

    function delVisitedViews(view) {
        for (const [i, v] of visitedViews.value.entries()) {
            if (v.path === view.path) {
                visitedViews.value.splice(i, 1);
                break;
            }
        }
        persistVisitedViews(visitedViews.value);
    }

    function delAllVisitedViews(view) {
        visitedViews.value = visitedViews.value.filter(v => v.path === view.path);
        persistVisitedViews(visitedViews.value);
    }

    function delLeftVisitedViews(view) {
        for (const [i, v] of visitedViews.value.entries()) {
            if (v.path === view.path) {
                visitedViews.value = visitedViews.value.slice(i);
                break;
            }
        }
        persistVisitedViews(visitedViews.value);
    }
    function delRightVisitedViews(view) {
        for (const [i, v] of visitedViews.value.entries()) {
            if (v.path === view.path) {
                visitedViews.value = visitedViews.value.slice(0, i + 1);
                break;
            }
        }
        persistVisitedViews(visitedViews.value);
    }

    function addCachedViews(view) {
        if (cachedViews.value.includes(view.name)) return;
        if (!view.meta.noCache) cachedViews.value.push(view.name);
    }

    function delCachedViews(view) {
        visitedViews.value = visitedViews.value.filter(v => v !== view.name);
    }

    function delCachedVisitedViews() {
        cachedViews.value = [];
    }

    return {
        visitedViews,
        cachedViews,
        addVisitedViews,
        delVisitedViews,
        delAllVisitedViews,
        delLeftVisitedViews,
        delRightVisitedViews
    }
})