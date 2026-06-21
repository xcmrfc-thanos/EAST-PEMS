import request from '../../utils/request';

const url = '/api/v1/attachment';

export function getAttachment(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function uploadAttachment(data) {
  return request({
    url: `${url}/upload`,
    method: 'post',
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

export function updateAttachment(data) {
  return request({
    url,
    method: 'put',
    data,
  });
}
