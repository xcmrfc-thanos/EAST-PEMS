<template>
  <template v-for="menu in props.menuList" :key="menu.menuId">
    <a-sub-menu
      v-if="menu.children && menu.menuType === 'M' && String(menu.visible) === '0'"
      :key="menu.path"
    >
      <template #icon>
        <component :is="menu.icon || 'IconApps'" class="menu-icon" />
      </template>
      <template #title>{{ menu.title }}</template>
      <sub-menu :menuList="menu.children" />
    </a-sub-menu>
    <a-menu-item
      v-if="menu.menuType === 'C' && String(menu.visible) === '0'"
      :key="menu.path"
    >
      <template #icon>
        <component :is="menu.icon || 'IconMenu'" class="menu-icon" />
      </template>
      {{ menu.title }}
    </a-menu-item>
  </template>
</template>

<script setup>

const props = defineProps({
  menuList: {
    type: Array,
    default: () => [],
  },
});
</script>

<style lang="scss" scoped>
.menu-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  line-height: 1;
  margin-right: 6px;
}
</style>
