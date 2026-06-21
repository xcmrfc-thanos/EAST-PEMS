<template>
  <div class="app-container">
    <a-card :bordered="false" class="panel-card">
      <a-form :model="queryModel" class="project-query-form" auto-label-width>
        <a-row :gutter="16" align="start" class="query-row">
          <slot name="query-first" />
          <a-col :xs="24" :sm="24" :md="8" :lg="8" :xl="8" class="query-form-actions">
            <a-form-item hide-label>
              <a-space>
                <a-button type="primary" @click="emit('search')">
                  <icon-search /> 搜索
                </a-button>
                <a-button @click="emit('reset')">
                  <icon-loop /> 重置
                </a-button>
              </a-space>
            </a-form-item>
          </a-col>
        </a-row>
        <slot name="query-more" />
      </a-form>

      <div v-if="$slots.toolbar" class="table-toolbar">
        <slot name="toolbar" />
      </div>

      <slot />
    </a-card>
  </div>
</template>

<script setup>
/**
 * 工程模块列表页统一布局：搜索区一行三列，首行末列放搜索/重置，操作按钮在表格左上方。
 */
defineProps({
  queryModel: {
    type: Object,
    required: true,
  },
});

const emit = defineEmits(['search', 'reset']);
</script>

<style scoped lang="scss">
.panel-card {
  border-radius: 8px;
}

.project-query-form {
  margin-bottom: 4px;

  :deep(.arco-form-item) {
    margin-bottom: 16px;
  }

  :deep(.arco-input-wrapper),
  :deep(.arco-select),
  :deep(.arco-picker) {
    width: 100%;
  }

  .query-form-actions {
    :deep(.arco-form-item) {
      margin-bottom: 16px;
    }
  }
}

.query-row-more {
  margin-top: 0;
}

.table-toolbar {
  margin-bottom: 12px;
}
</style>
