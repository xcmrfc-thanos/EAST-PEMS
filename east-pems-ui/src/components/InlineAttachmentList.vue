<template>
  <div class="inline-attachment-list">
    <div
      class="upload-dropzone"
      :class="{ 'is-dragover': dragOver, 'is-uploading': uploading }"
      tabindex="0"
      @click="triggerFilePick"
      @dragover.prevent="dragOver = true"
      @dragleave.prevent="dragOver = false"
      @drop.prevent="handleDrop"
      @paste="handlePaste"
    >
      <icon-upload class="upload-icon" />
      <div class="upload-title">{{ uploadTitle }}</div>
      <div class="upload-hint">{{ acceptHint }}</div>
      <div class="upload-extra">支持多文件、拖拽上传、Ctrl+V 粘贴截图</div>
      <a-progress
        v-if="uploading"
        :percent="toArcoProgressPercent(uploadPercent)"
        :status="uploadPercent >= 100 ? 'success' : 'normal'"
        size="small"
        style="width: 260px; margin-top: 8px"
      />
      <div v-if="uploading && uploadStatusText" class="upload-status">{{ uploadStatusText }}</div>
    </div>

    <div v-if="fileList.length" class="file-list">
      <div v-for="item in fileList" :key="item.filePath" class="file-card">
        <div class="file-card-main">
          <icon-file class="file-icon" />
          <div class="file-info">
            <div class="file-name" :title="item.fileName">{{ item.fileName }}</div>
            <div class="file-meta">
              <span>{{ formatFileSize(item.fileSize) }}</span>
              <span>{{ item.category || category }}</span>
            </div>
          </div>
        </div>
        <a-space wrap>
          <a-button type="text" size="small" @click="handlePreview(item)"><icon-eye /> 预览</a-button>
          <a-button type="text" size="small" @click="handleDownload(item)"><icon-download /> 下载</a-button>
          <a-button type="text" size="small" status="danger" @click="removeFile(item)"><icon-delete /> 移除</a-button>
        </a-space>
      </div>
    </div>
    <a-empty v-else description="暂无附件，请上传审计报告、结算单等资料" />

    <input
      ref="fileInputRef"
      type="file"
      class="inline-attachment-input"
      :accept="accept"
      multiple
      @change="handleFileInputChange"
    />

    <AttachmentPreviewModal ref="previewModalRef" />
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { Message } from '@arco-design/web-vue';
import { IconDelete, IconDownload, IconEye, IconFile, IconUpload } from '@arco-design/web-vue/es/icon';
import AttachmentPreviewModal from '@/components/AttachmentPreviewModal.vue';
import { downloadAttachment, getAttachment } from '@/api/project/attachment';
import { buildFileUrl, formatFileSize, validateFileExtension } from '@/utils/file';
import { chunkThresholdLabelMB, formatUploadError, shouldUseChunkUpload, toArcoProgressPercent, uploadProjectAttachment } from '@/utils/chunk-upload';

const props = defineProps({
  projectId: { type: [Number, String], default: '' },
  auditId: { type: [Number, String], default: '' },
  contractId: { type: [Number, String], default: '' },
  category: { type: String, required: true },
  accept: { type: String, default: '.pdf,.jpg,.jpeg,.png,.doc,.docx,.xls,.xlsx' },
  maxSizeMB: { type: Number, default: 4096 },
  ensureContext: { type: Function, default: null },
});

const fileInputRef = ref(null);
const previewModalRef = ref(null);
const uploading = ref(false);
const uploadPercent = ref(0);
const uploadStatusText = ref('');
const dragOver = ref(false);
const fileList = ref([]);
const resolvedProjectId = ref(Number(props.projectId) || 0);

const uploadTitle = computed(() => {
  if (uploading.value) return '正在上传...';
  if (resolvedProjectId.value > 0) return '拖拽文件到此处，或点击上传（可多选）';
  if (props.ensureContext) return '点击上传（请先选择所属项目）';
  return '拖拽文件到此处，或点击上传';
});

const acceptHint = computed(() => {
  const extText = props.accept.replace(/\./g, '').replace(/,/g, ' / ').toUpperCase();
  const threshold = chunkThresholdLabelMB();
  return `支持 ${extText || '常见文档'}，单个不超过 ${props.maxSizeMB}MB；超过 ${threshold}MB 分片，支持断点续传`;
});

/**
 * 加载已关联到审计记录的附件。
 */
const loadLinkedAttachments = async () => {
  const projectId = resolvedProjectId.value;
  const auditId = Number(props.auditId);
  if (!projectId || !auditId) {
    return;
  }
  const res = await getAttachment({
    pageIndex: 1,
    pageSize: 9999,
    projectId,
    auditId,
  });
  if (res.code === 200) {
    const linked = res.data.list || [];
    const map = new Map(fileList.value.map((item) => [item.filePath, item]));
    linked.forEach((item) => map.set(item.filePath, item));
    fileList.value = Array.from(map.values());
  }
};

/**
 * 上传前确保上下文可用。
 */
const prepareUploadContext = async () => {
  if (resolvedProjectId.value > 0) {
    return resolvedProjectId.value;
  }
  if (props.ensureContext) {
    const projectId = await props.ensureContext();
    const nextId = Number(projectId || props.projectId);
    if (nextId > 0) {
      resolvedProjectId.value = nextId;
      return nextId;
    }
  }
  return 0;
};

/**
 * 打开文件选择框。
 */
const triggerFilePick = async () => {
  if (uploading.value) {
    return;
  }
  const projectId = await prepareUploadContext();
  if (!projectId) {
    Message.warning('请先选择所属项目');
    return;
  }
  fileInputRef.value?.click();
};

/**
 * 校验待上传文件。
 */
const validateFile = (file) => {
  if (!validateFileExtension(file, props.accept)) {
    Message.warning(`${file.name} 格式不支持`);
    return false;
  }
  if (file.size > props.maxSizeMB * 1024 * 1024) {
    Message.warning(`${file.name} 超过 ${props.maxSizeMB}MB 限制`);
    return false;
  }
  return true;
};

/**
 * 上传单个文件并追加到列表。
 */
const uploadOne = async (file, projectId, onProgress) => {
  if (!validateFile(file)) {
    return null;
  }
  const res = await uploadProjectAttachment(
    file,
    {
      projectId,
      category: props.category,
      contractId: props.contractId,
      auditId: props.auditId,
    },
    onProgress,
    (text) => {
      uploadStatusText.value = text;
    },
  );
  if (res.code === 200) {
    const item = {
      attachmentId: res.data.attachmentId,
      fileName: res.data.fileName,
      filePath: res.data.filePath,
      fileSize: file.size,
      category: props.category,
    };
    if (!fileList.value.some((row) => row.filePath === item.filePath)) {
      fileList.value.unshift(item);
    }
    return item;
  }
  Message.error(res.msg || `${file.name} 上传失败`);
  return null;
};

/**
 * 批量上传文件。
 */
const uploadFiles = async (files) => {
  const list = Array.from(files || []).filter(Boolean);
  if (!list.length) {
    return;
  }
  const projectId = await prepareUploadContext();
  if (!projectId) {
    Message.warning('请先选择所属项目');
    return;
  }

  uploading.value = true;
  uploadPercent.value = 0;
  let successCount = 0;
  try {
    for (let i = 0; i < list.length; i += 1) {
      const file = list[i];
      uploadStatusText.value = shouldUseChunkUpload(file.size)
        ? `分片上传 ${file.name}（${i + 1}/${list.length}）`
        : `上传 ${file.name}（${i + 1}/${list.length}）`;
      // eslint-disable-next-line no-await-in-loop
      const item = await uploadOne(file, projectId, (pct) => {
        const base = (i / list.length) * 100;
        uploadPercent.value = Math.round(base + pct / list.length);
      });
      if (item) {
        successCount += 1;
      }
    }
    if (successCount > 0) {
      Message.success(`成功上传 ${successCount} 个文件`);
    }
  } finally {
    uploading.value = false;
    uploadPercent.value = 0;
    uploadStatusText.value = '';
  }
};

const handleDrop = (event) => {
  dragOver.value = false;
  uploadFiles(event.dataTransfer?.files);
};

const handlePaste = (event) => {
  const files = event.clipboardData?.files;
  if (!files?.length) {
    return;
  }
  event.preventDefault();
  uploadFiles(files);
};

const handleFileInputChange = (event) => {
  uploadFiles(event.target.files);
  event.target.value = '';
};

/**
 * 页内预览附件。
 */
const handlePreview = (item) => {
  previewModalRef.value?.open({
    attachmentId: item.attachmentId,
    fileName: item.fileName,
    filePath: item.filePath,
  });
};

/**
 * 下载附件。
 */
const handleDownload = async (item) => {
  if (!item.attachmentId) {
    window.open(buildFileUrl(item.filePath), '_blank', 'noopener,noreferrer');
    return;
  }
  const blob = await downloadAttachment(item.attachmentId);
  const url = window.URL.createObjectURL(new Blob([blob]));
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', item.fileName || '附件');
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
};

/**
 * 从当前列表移除（不删除资料库文件）。
 */
const removeFile = (item) => {
  fileList.value = fileList.value.filter((row) => row.filePath !== item.filePath);
};

/**
 * 返回待绑定文件路径列表。
 */
const getFilePaths = () => fileList.value.map((item) => item.filePath).filter(Boolean);

/**
 * 清空列表展示。
 */
const clearFiles = () => {
  fileList.value = [];
};

watch(
  () => props.projectId,
  (value) => {
    resolvedProjectId.value = Number(value) || 0;
  },
  { immediate: true }
);

watch(
  () => [resolvedProjectId.value, props.auditId],
  async () => {
    if (Number(props.auditId) > 0) {
      await loadLinkedAttachments();
    }
  },
  { immediate: true }
);

defineExpose({ getFilePaths, clearFiles });
</script>

<style scoped lang="scss">
.inline-attachment-list {
  width: 100%;
}

.upload-dropzone {
  border: 1px dashed var(--color-border-3);
  border-radius: 8px;
  padding: 18px 16px;
  text-align: center;
  cursor: pointer;
  background: var(--color-fill-1);
  transition: border-color 0.2s ease, background 0.2s ease;
  outline: none;

  &:hover,
  &.is-dragover,
  &:focus-visible {
    border-color: rgb(var(--primary-6));
    background: rgb(var(--primary-1));
  }
}

.upload-icon {
  font-size: 28px;
  color: rgb(var(--primary-6));
}

.upload-title {
  margin-top: 8px;
  color: var(--color-text-1);
  font-size: 14px;
}

.upload-hint,
.upload-extra,
.upload-status {
  margin-top: 4px;
  color: var(--color-text-3);
  font-size: 12px;
}

.file-list {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-card {
  border: 1px solid var(--color-border-2);
  border-radius: 8px;
  padding: 12px 14px;
  background: var(--color-bg-2);
}

.file-card-main {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 8px;
}

.file-icon {
  font-size: 24px;
  color: rgb(var(--primary-6));
  margin-top: 2px;
}

.file-name {
  font-size: 14px;
  color: var(--color-text-1);
  word-break: break-all;
}

.file-meta {
  display: flex;
  gap: 12px;
  margin-top: 4px;
  font-size: 12px;
  color: var(--color-text-3);
}

.inline-attachment-input {
  display: none;
}
</style>
