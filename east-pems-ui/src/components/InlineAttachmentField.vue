<template>
  <div class="inline-attachment-field">
    <a-alert v-if="!canUpload && !ensureContext" type="info" show-icon>
      请先选择或保存所属项目，再上传资料。上传后会自动写入「资料附件」。
    </a-alert>

    <div
      v-else-if="!currentFile"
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
      <div v-if="ensureContext && !canUpload" class="upload-extra">支持 Ctrl+V 粘贴截图上传</div>
      <a-progress
        v-if="uploading"
        :percent="toArcoProgressPercent(uploadPercent)"
        :status="uploadPercent >= 100 ? 'success' : 'normal'"
        size="small"
        style="width: 260px; margin-top: 8px"
      />
      <div v-if="uploading && uploadStatusText" class="upload-status">{{ uploadStatusText }}</div>
    </div>

    <div v-if="currentFile" class="file-card">
      <div class="file-card-main">
        <icon-file class="file-icon" />
        <div class="file-info">
          <div class="file-name" :title="currentFile.fileName">{{ currentFile.fileName }}</div>
          <div class="file-meta">
            <span>{{ formatFileSize(currentFile.fileSize) }}</span>
            <span>{{ currentFile.category || category }}</span>
          </div>
        </div>
      </div>
      <a-space wrap>
        <a-button type="text" size="small" @click="handlePreview"><icon-eye /> 预览</a-button>
        <a-button type="text" size="small" @click="handleDownload"><icon-download /> 下载</a-button>
        <a-button type="text" size="small" @click="triggerFilePick"><icon-upload /> 替换</a-button>
        <a-button type="text" size="small" status="danger" @click="clearFile"><icon-delete /> 移除</a-button>
      </a-space>
    </div>

    <a-collapse v-if="canUpload || ensureContext" :bordered="false" class="library-collapse">
      <a-collapse-item key="library" header="从资料库选择已有附件">
        <a-select
          :model-value="modelValue"
          placeholder="搜索并选择已有附件"
          allow-clear
          allow-search
          :disabled="!Number(resolvedProjectId)"
          @update:model-value="handleSelectExisting"
        >
          <a-option v-for="item in attachmentOptions" :key="item.attachmentId" :value="item.filePath">
            {{ item.fileName }}（{{ item.category }}）
          </a-option>
        </a-select>
      </a-collapse-item>
    </a-collapse>

    <input
      ref="fileInputRef"
      type="file"
      class="inline-attachment-input"
      :accept="accept"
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
import {
  downloadAttachment,
  getAttachment,
} from '@/api/project/attachment';
import { buildFileUrl, formatFileSize, validateFileExtension } from '@/utils/file';
import { chunkThresholdLabelMB, formatUploadError, shouldUseChunkUpload, toArcoProgressPercent, uploadProjectAttachment } from '@/utils/chunk-upload';

const props = defineProps({
  modelValue: { type: String, default: '' },
  projectId: { type: [Number, String], default: '' },
  category: { type: String, required: true },
  contractId: { type: [Number, String], default: '' },
  paymentId: { type: [Number, String], default: '' },
  auditId: { type: [Number, String], default: '' },
  accept: { type: String, default: '.pdf,.jpg,.jpeg,.png,.doc,.docx,.xls,.xlsx' },
  maxSizeMB: { type: Number, default: 4096 },
  disabled: { type: Boolean, default: false },
  ensureContext: { type: Function, default: null },
});

const emit = defineEmits(['update:modelValue', 'uploaded', 'context-ready']);

const fileInputRef = ref(null);
const previewModalRef = ref(null);
const uploading = ref(false);
const uploadPercent = ref(0);
const uploadStatusText = ref('');
const dragOver = ref(false);
const attachmentOptions = ref([]);
const currentFile = ref(null);
const resolvedProjectId = ref(Number(props.projectId) || 0);

const canUpload = computed(() => !props.disabled && resolvedProjectId.value > 0);

const uploadTitle = computed(() => {
  if (uploading.value) return '正在上传...';
  if (canUpload.value) return '拖拽文件到此处，或点击上传';
  if (props.ensureContext) return '点击上传（将自动暂存当前表单）';
  return '拖拽文件到此处，或点击上传';
});

const acceptHint = computed(() => {
  const extText = props.accept.replace(/\./g, '').replace(/,/g, ' / ').toUpperCase();
  const threshold = chunkThresholdLabelMB();
  return `支持 ${extText || '常见文档'}，单个不超过 ${props.maxSizeMB}MB；超过 ${threshold}MB 分片上传，支持断点续传`;
});

/**
 * 同步当前选中附件的展示信息。
 */
const syncCurrentFile = () => {
  if (!props.modelValue) {
    currentFile.value = null;
    return;
  }
  const matched = attachmentOptions.value.find((item) => item.filePath === props.modelValue);
  if (matched) {
    currentFile.value = matched;
    return;
  }
  if (currentFile.value?.filePath === props.modelValue) {
    return;
  }
  currentFile.value = {
    attachmentId: 0,
    fileName: props.modelValue.split('/').pop() || '已选附件',
    filePath: props.modelValue,
    fileSize: 0,
    category: props.category,
  };
};

/**
 * 加载当前项目下可选附件。
 */
const loadAttachmentOptions = async () => {
  const projectId = resolvedProjectId.value;
  if (!projectId) {
    attachmentOptions.value = [];
    syncCurrentFile();
    return;
  }
  const params = { pageIndex: 1, pageSize: 9999, projectId };
  if (props.category) {
    params.category = props.category;
  }
  const res = await getAttachment(params);
  if (res.code === 200) {
    attachmentOptions.value = res.data.list || [];
    syncCurrentFile();
  }
};

/**
 * 上传前确保项目上下文已就绪（含自动暂存）。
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
      emit('context-ready', nextId);
      await loadAttachmentOptions();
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
  if (!canUpload.value && props.ensureContext) {
    const ready = await prepareUploadContext();
    if (!ready) {
      return;
    }
  }
  if (!canUpload.value) {
    Message.warning('请先选择或保存所属项目');
    return;
  }
  fileInputRef.value?.click();
};

/**
 * 校验待上传文件。
 */
const validateFile = (file) => {
  if (!file) {
    return false;
  }
  if (!validateFileExtension(file, props.accept)) {
    Message.warning(`文件格式不支持，请上传 ${props.accept} 类型文件`);
    return false;
  }
  const maxBytes = props.maxSizeMB * 1024 * 1024;
  if (file.size > maxBytes) {
    Message.warning(`文件大小不能超过 ${props.maxSizeMB}MB`);
    return false;
  }
  return true;
};

/**
 * 执行上传并回填表单字段。
 */
const uploadFile = async (file) => {
  if (!validateFile(file)) {
    return;
  }

  const projectId = await prepareUploadContext();
  if (!projectId) {
    Message.warning('请先完善必填信息后再上传');
    return;
  }

  uploading.value = true;
  uploadPercent.value = 0;
  uploadStatusText.value = shouldUseChunkUpload(file.size) ? '分片上传中…' : '上传中…';
  try {
    const res = await uploadProjectAttachment(
      file,
      {
        projectId,
        category: props.category,
        contractId: props.contractId,
        paymentId: props.paymentId,
        auditId: props.auditId,
      },
      (percent) => {
        uploadPercent.value = percent;
      },
      (text) => {
        uploadStatusText.value = text;
      },
    );
    if (res.code === 200) {
      Message.success('上传成功，已写入资料附件');
      currentFile.value = {
        attachmentId: res.data.attachmentId,
        fileName: res.data.fileName,
        filePath: res.data.filePath,
        fileSize: file.size,
        category: props.category,
      };
      emit('update:modelValue', res.data.filePath);
      emit('uploaded', res.data);
      await loadAttachmentOptions();
    } else {
      Message.error(res.msg || '上传失败');
    }
  } catch (error) {
    Message.error(formatUploadError(error));
  } finally {
    uploading.value = false;
    uploadPercent.value = 0;
    uploadStatusText.value = '';
  }
};

/**
 * 处理拖拽上传。
 */
const handleDrop = (event) => {
  dragOver.value = false;
  const file = event.dataTransfer?.files?.[0];
  uploadFile(file);
};

/**
 * 处理粘贴上传（截图场景）。
 */
const handlePaste = (event) => {
  const file = event.clipboardData?.files?.[0];
  if (!file) {
    return;
  }
  event.preventDefault();
  uploadFile(file);
};

/**
 * 处理点击选择上传。
 */
const handleFileInputChange = (event) => {
  const file = event.target.files?.[0];
  event.target.value = '';
  uploadFile(file);
};

/**
 * 从资料库选择已有附件。
 */
const handleSelectExisting = (filePath) => {
  emit('update:modelValue', filePath || '');
  syncCurrentFile();
};

/**
 * 页内预览当前附件。
 */
const handlePreview = async () => {
  if (currentFile.value?.attachmentId) {
    previewModalRef.value?.open({
      attachmentId: currentFile.value.attachmentId,
      fileName: currentFile.value.fileName,
      filePath: currentFile.value.filePath,
    });
    return;
  }
  if (currentFile.value?.filePath) {
    previewModalRef.value?.open({
      fileName: currentFile.value.fileName,
      filePath: currentFile.value.filePath,
      url: buildFileUrl(currentFile.value.filePath),
    });
  }
};

/**
 * 下载当前附件。
 */
const handleDownload = async () => {
  if (!currentFile.value?.attachmentId) {
    if (currentFile.value?.filePath) {
      window.open(buildFileUrl(currentFile.value.filePath), '_blank', 'noopener,noreferrer');
    }
    return;
  }
  const blob = await downloadAttachment(currentFile.value.attachmentId);
  const url = window.URL.createObjectURL(new Blob([blob]));
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', currentFile.value.fileName || '附件');
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
};

/**
 * 清除当前选择，不影响资料库已有文件。
 */
const clearFile = () => {
  currentFile.value = null;
  emit('update:modelValue', '');
};

watch(
  () => props.projectId,
  (value) => {
    resolvedProjectId.value = Number(value) || 0;
  },
  { immediate: true }
);

watch(
  () => [resolvedProjectId.value, props.category, props.modelValue],
  () => {
    loadAttachmentOptions();
  },
  { immediate: true }
);
</script>

<style scoped lang="scss">
.inline-attachment-field {
  width: 100%;
}

.upload-dropzone {
  border: 1px dashed var(--color-border-3);
  border-radius: 8px;
  padding: 20px 16px;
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

  &.is-uploading {
    cursor: progress;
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

.file-card {
  margin-top: 10px;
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

.library-collapse {
  margin-top: 8px;
}

.inline-attachment-input {
  display: none;
}
</style>
