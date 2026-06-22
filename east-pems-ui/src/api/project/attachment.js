import request from '../../utils/request';

const url = '/api/v1/attachment';

export function getAttachment(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function uploadAttachment(data, config = {}) {
  return request({
    url: `${url}/upload`,
    method: 'post',
    data,
    timeout: 0,
    ...config,
  });
}

/**
 * 初始化分片上传（断点续传：返回 uploadId 与已上传分片）。
 */
export function initAttachmentChunkUpload(data) {
  return request({
    url: `${url}/upload-chunk/init`,
    method: 'post',
    data,
    timeout: 0,
  });
}

/**
 * 上传单个分片（大文件）。
 */
export function uploadAttachmentChunk(data, config = {}) {
  return request({
    url: `${url}/upload-chunk`,
    method: 'post',
    data,
    timeout: 0,
    ...config,
  });
}

/**
 * 合并分片并创建附件记录。
 */
export function mergeAttachmentChunks(data) {
  return request({
    url: `${url}/upload-merge`,
    method: 'post',
    data,
    timeout: 0,
  });
}

/**
 * 业务单保存后，将附件与合同/支付/审计记录关联。
 */
export function bindAttachment(data) {
  return request({
    url: `${url}/bind`,
    method: 'put',
    data,
  });
}

export function previewAttachment(id) {
  return request({
    url: `${url}/${id}/preview`,
    method: 'get',
  });
}

export function downloadAttachment(id) {
  return request({
    url: `${url}/${id}/download`,
    method: 'get',
    responseType: 'blob',
  });
}

export function deleteAttachment(data) {
  return request({
    url,
    method: 'delete',
    data,
  });
}

export function updateAttachment(data, config = {}) {
  return request({
    url,
    method: 'put',
    data,
    timeout: data instanceof FormData ? 0 : 8000,
    ...config,
  });
}
