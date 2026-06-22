<template>
  <a-select
    :model-value="modelValue"
    :placeholder="placeholder"
    allow-clear
    allow-search
    allow-create
    :filter-option="false"
    :loading="loading"
    @update:model-value="emit('update:modelValue', $event)"
    @search="handleSearch"
    @dropdown-visible-change="handleDropdownVisible"
  >
    <a-option v-for="item in displayOptions" :key="item" :value="item">{{ item }}</a-option>
  </a-select>
</template>

<script setup>
import { computed, ref } from 'vue';
import { searchOrgNames } from '@/api/project/project';

const props = defineProps({
  modelValue: { type: String, default: '' },
  placeholder: { type: String, default: '输入关键字搜索，常用单位优先展示' },
});

const emit = defineEmits(['update:modelValue']);

const loading = ref(false);
const options = ref([]);
let searchTimer = null;

/**
 * 合并当前值与搜索结果，避免编辑时已选单位不在列表中。
 */
const displayOptions = computed(() => {
  const names = [...options.value];
  const current = (props.modelValue || '').trim();
  if (current && !names.includes(current)) {
    names.unshift(current);
  }
  return names;
});

/**
 * 请求单位名称列表。
 */
const fetchOptions = async (keyword = '') => {
  loading.value = true;
  try {
    const res = await searchOrgNames({ keyword, pageSize: 30 });
    if (res.code === 200) {
      options.value = res.data || [];
    }
  } finally {
    loading.value = false;
  }
};

/**
 * 下拉展开时加载默认列表。
 */
const handleDropdownVisible = (visible) => {
  if (visible && options.value.length === 0) {
    fetchOptions('');
  }
};

/**
 * 输入关键字时防抖远程搜索。
 */
const handleSearch = (keyword) => {
  if (searchTimer) {
    clearTimeout(searchTimer);
  }
  searchTimer = setTimeout(() => {
    fetchOptions(keyword || '');
  }, 300);
};
</script>
