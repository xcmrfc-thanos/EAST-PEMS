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
      <iframe v-if="previewType === 'pdf'" :src="previewUrl" class="preview-frame" title="附件预览" />
      <img v-else-if="previewType === 'image'" :src="previewUrl" class="preview-image" alt="附件预览" />
      <div v-else class="preview-fallback">
        <icon-file class="preview-fallback-icon" />
        <div>该格式暂不支持在线预览，请下载后查看。</div>
        <a-button type="primary" style="margin-top: 12px" @click="handleDownload">
          <icon-download /> 下载文件
        </a-button>
      </div>
    </a-spin>
  </a-modal>
</template>

<script setup>
import { computed, ref } from 'vue';
import { Message } from '@arco-design/web-vue';
import { IconDownload, IconFile } from '@arco-design/web-vue/es/icon';
import { downloadAttachment, previewAttachment } from '@/api/project/attachment';
import { buildFileUrl, guessPreviewType } from '@/utils/file';

const visible = ref(false);
const loading = ref(false);
const title = ref('');
const previewUrl = ref('');
const previewType = ref('other');
const currentAttachmentId = ref(0);
const currentFileName = ref('');

/**
 * 打开附件预览弹窗。
 */
const open = async ({ attachmentId, fileName, filePath, url }) => {
  visible.value = true;
  loading.value = true;
  title.value = fileName || '附件预览';
  currentFileName.value = fileName || '附件';
  currentAttachmentId.value = attachmentId || 0;
  previewUrl.value = '';
  previewType.value = 'other';

  try {
    let targetUrl = url || '';
    if (attachmentId) {
      const res = await previewAttachment(attachmentId);
      if (res.code === 200) {
        const payload = res.data || {};
        targetUrl = payload.url || payload.filePath || filePath || '';
        title.value = payload.fileName || fileName || title.value;
        currentFileName.value = title.value;
      } else {
        Message.error(res.msg || '预览失败');
      }
    } else if (filePath) {
      targetUrl = filePath;
    }

    previewUrl.value = buildFileUrl(targetUrl);
    previewType.value = guessPreviewType(currentFileName.value, targetUrl);
  } catch (error) {
    Message.error(error?.message || '预览失败');
  } finally {
    loading.value = false;
  }
};

/**
 * 下载当前预览附件。
 */
const handleDownload = async () => {
  if (currentAttachmentId.value) {
    const blob = await downloadAttachment(currentAttachmentId.value);
    const url = window.URL.createObjectURL(new Blob([blob]));
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', currentFileName.value || '附件');
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
    return;
  }
  if (previewUrl.value) {
    window.open(previewUrl.value, '_blank', 'noopener,noreferrer');
  }
};

/**
 * 关闭弹窗并清理预览地址。
 */
const handleClose = () => {
  previewUrl.value = '';
};

defineExpose({ open });
</script>

<style scoped lang="scss">
.preview-frame {
  width: 100%;
  height: 72vh;
  border: none;
  border-radius: 6px;
  background: var(--color-fill-2);
}

.preview-image {
  display: block;
  max-width: 100%;
  max-height: 72vh;
  margin: 0 auto;
  border-radius: 6px;
}

.preview-fallback {
  min-height: 240px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--color-text-2);
}

.preview-fallback-icon {
  font-size: 42px;
  margin-bottom: 12px;
  color: var(--color-text-3);
}
</style>
