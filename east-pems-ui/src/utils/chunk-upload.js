import {
  initAttachmentChunkUpload,
  mergeAttachmentChunks,
  uploadAttachment,
  uploadAttachmentChunk,
} from '@/api/project/attachment';

/** 超过此大小走分片上传（100MB，兼顾稳定性与实现成本） */
export const CHUNK_THRESHOLD_BYTES = 100 * 1024 * 1024;

/** 每片大小 5MB */
export const CHUNK_SIZE_BYTES = 5 * 1024 * 1024;

/**
 * 生成文件指纹（同文件同项目 → 同一 uploadId，可断点续传）。
 */
export function buildUploadFingerprint(file, projectId) {
  return `${file.name}|${file.size}|${file.lastModified}|${projectId}`;
}

/**
 * 计算指定分片的字节大小。
 */
function chunkByteSize(index, totalChunks, fileSize) {
  if (index < totalChunks - 1) {
    return CHUNK_SIZE_BYTES;
  }
  const remainder = fileSize % CHUNK_SIZE_BYTES;
  return remainder > 0 ? remainder : CHUNK_SIZE_BYTES;
}

/**
 * 将业务字段写入 FormData。
 */
function appendMeta(formData, file, meta) {
  formData.append('projectId', String(meta.projectId));
  formData.append('category', meta.category || '');
  if (meta.contractId) {
    formData.append('contractId', String(meta.contractId));
  }
  if (meta.paymentId) {
    formData.append('paymentId', String(meta.paymentId));
  }
  if (meta.auditId) {
    formData.append('auditId', String(meta.auditId));
  }
  if (meta.remark) {
    formData.append('remark', meta.remark);
  }
  formData.append('file', file);
}

/**
 * 将 0–100 的上传进度转为 Arco Progress 所需的 0–1。
 */
export function toArcoProgressPercent(percent0to100) {
  const value = Number(percent0to100 || 0);
  return Math.min(1, Math.max(0, value / 100));
}

/**
 * 解析上传异常信息（axios 拦截器可能 reject 字符串）。
 */
export function formatUploadError(error, fallback = '上传失败') {
  if (typeof error === 'string' && error.trim()) {
    return error;
  }
  return error?.message || fallback;
}

/**
 * 校验附件接口响应，失败时抛出带 msg 的 Error。
 */
function assertAttachmentResponse(res, fallbackMsg) {
  if (!res || res.code !== 200) {
    throw new Error(res?.msg || fallbackMsg);
  }
  return res;
}

/**
 * 普通整文件上传（带 axios 上传进度）。
 */
async function uploadWholeFile(file, meta, onProgress) {
  const formData = new FormData();
  appendMeta(formData, file, meta);
  const res = await uploadAttachment(formData, {
    onUploadProgress: (event) => {
      if (!event.total) {
        return;
      }
      onProgress?.(Math.round((event.loaded / event.total) * 100));
    },
  });
  return assertAttachmentResponse(res, '上传失败');
}

/**
 * 根据已上传分片计算进度并上报。
 */
function reportChunkProgress(file, totalChunks, uploadedSet, currentChunkLoaded, onProgress) {
  let uploadedBytes = 0;
  uploadedSet.forEach((index) => {
    uploadedBytes += chunkByteSize(index, totalChunks, file.size);
  });
  uploadedBytes += currentChunkLoaded;
  onProgress?.(Math.min(99, Math.round((uploadedBytes / file.size) * 100)));
}

/**
 * 分片上传大文件并合并（支持断点续传）。
 */
async function uploadChunkedFile(file, meta, onProgress, onStatus) {
  const totalChunks = Math.ceil(file.size / CHUNK_SIZE_BYTES);
  const fingerprint = buildUploadFingerprint(file, meta.projectId);

  const initRes = assertAttachmentResponse(
    await initAttachmentChunkUpload({
      fingerprint,
      fileName: file.name,
      fileSize: file.size,
      totalChunks,
      projectId: meta.projectId,
    }),
    '分片上传初始化失败',
  );

  const { uploadId, uploadedChunks = [], resumed } = initRes.data || {};
  const uploadedSet = new Set(uploadedChunks);
  if (resumed) {
    onStatus?.(`续传 ${file.name}，已跳过 ${uploadedChunks.length}/${totalChunks} 片`);
  }

  reportChunkProgress(file, totalChunks, uploadedSet, 0, onProgress);

  for (let index = 0; index < totalChunks; index += 1) {
    if (uploadedSet.has(index)) {
      continue;
    }
    const start = index * CHUNK_SIZE_BYTES;
    const end = Math.min(start + CHUNK_SIZE_BYTES, file.size);
    const chunkBlob = file.slice(start, end);
    const formData = new FormData();
    formData.append('uploadId', uploadId);
    formData.append('chunkIndex', String(index));
    formData.append('totalChunks', String(totalChunks));
    formData.append('fileName', file.name);
    formData.append('fileSize', String(file.size));
    formData.append('projectId', String(meta.projectId));
    formData.append('chunk', chunkBlob, `${file.name}.part${index}`);

    // eslint-disable-next-line no-await-in-loop
    assertAttachmentResponse(
      await uploadAttachmentChunk(formData, {
        onUploadProgress: (event) => {
          reportChunkProgress(file, totalChunks, uploadedSet, event.loaded || 0, onProgress);
        },
      }),
      `分片 ${index + 1}/${totalChunks} 上传失败`,
    );
    uploadedSet.add(index);
    reportChunkProgress(file, totalChunks, uploadedSet, 0, onProgress);
  }

  onStatus?.('正在合并文件…');
  onProgress?.(99);
  const res = assertAttachmentResponse(
    await mergeAttachmentChunks({
      uploadId,
      fileName: file.name,
      fileSize: file.size,
      totalChunks,
      projectId: meta.projectId,
      category: meta.category,
      contractId: meta.contractId || 0,
      paymentId: meta.paymentId || 0,
      auditId: meta.auditId || 0,
      remark: meta.remark || '',
      mimeType: file.type || '',
      attachmentId: meta.attachmentId || 0,
    }),
    '分片合并失败',
  );
  onProgress?.(100);
  return res;
}

/**
 * 按文件大小自动选择整文件或分片上传，并回调 0–100 进度。
 * onStatus 可选，用于展示「续传」「合并」等状态文案。
 */
export async function uploadProjectAttachment(file, meta, onProgress, onStatus) {
  if (!file || !meta?.projectId) {
    throw new Error('上传参数不完整');
  }
  if (file.size > CHUNK_THRESHOLD_BYTES) {
    return uploadChunkedFile(file, meta, onProgress, onStatus);
  }
  return uploadWholeFile(file, meta, onProgress);
}

/**
 * 是否应使用分片上传。
 */
export function shouldUseChunkUpload(fileSize) {
  return Number(fileSize || 0) > CHUNK_THRESHOLD_BYTES;
}

/**
 * 格式化分片阈值说明文案。
 */
export function chunkThresholdLabelMB() {
  return Math.round(CHUNK_THRESHOLD_BYTES / 1024 / 1024);
}
