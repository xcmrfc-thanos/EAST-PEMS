<template>
  <a-modal
    v-model:visible="visible"
    :title="title || '附件预览'"
    width="860px"
    :footer="false"
    unmount-on-close
    modal-class="attachment-preview-modal"
    @close="handleClose"
  >
    <a-spin :loading="loading" style="width: 100%">
      <img v-if="previewUrl" :src="previewUrl" class="preview-image" alt="附件预览" />
    </a-spin>
  </a-modal>
</template>

<script setup>
import { ref } from 'vue';
import { Message, Modal } from '@arco-design/web-vue';
import { previewAttachment } from '@/api/project/attachment';
import { buildFileUrl, guessPreviewType } from '@/utils/file';

const visible = ref(false);
const loading = ref(false);
const title = ref('');
const previewUrl = ref('');

/**
 * 非图片附件：确认后在新标签页打开。
 */
const openInBrowser = (fullUrl, fileName) => {
  Modal.confirm({
    title: '打开附件预览',
    content: `「${fileName || '附件'}」将在新标签页打开，请留意浏览器标签栏。`,
    okText: '打开',
    cancelText: '取消',
    onOk: () => {
      window.open(fullUrl, '_blank', 'noopener,noreferrer');
    },
  });
};

/**
 * 打开附件预览：图片在弹窗内展示，其他格式确认后交给浏览器新标签打开。
 */
const open = async ({ attachmentId, fileName, filePath, url }) => {
  const likelyImage = guessPreviewType(fileName, filePath || url) === 'image';
  if (likelyImage) {
    visible.value = true;
  }
  loading.value = likelyImage;
  title.value = fileName || '附件预览';
  previewUrl.value = '';

  try {
    let targetUrl = url || '';
    let resolvedName = fileName || '附件';

    if (attachmentId) {
      const res = await previewAttachment(attachmentId);
      if (res.code === 200) {
        const payload = res.data || {};
        targetUrl = payload.url || payload.filePath || filePath || '';
        resolvedName = payload.fileName || fileName || title.value;
        title.value = resolvedName;
      } else {
        Message.error(res.msg || '预览失败');
        return;
      }
    } else if (filePath) {
      targetUrl = filePath;
    }

    const fullUrl = buildFileUrl(targetUrl);
    if (!fullUrl) {
      Message.error('无法获取文件地址');
      return;
    }

    const type = guessPreviewType(resolvedName, targetUrl);
    if (type !== 'image') {
      visible.value = false;
      openInBrowser(fullUrl, resolvedName);
      return;
    }

    visible.value = true;
    previewUrl.value = fullUrl;
  } catch (error) {
    Message.error(error?.message || '预览失败');
  } finally {
    loading.value = false;
  }
};

/**
 * 关闭弹窗并清理预览地址。
 */
const handleClose = () => {
  previewUrl.value = '';
  visible.value = false;
};

defineExpose({ open });
</script>

<style scoped lang="scss">
.preview-image {
  display: block;
  max-width: 100%;
  max-height: 72vh;
  margin: 0 auto;
  border-radius: 6px;
}
</style>
