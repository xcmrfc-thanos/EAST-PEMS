import request from '../../utils/request';

const url = '/api/v1/audit';

export function getAudit(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function addAudit(data) {
  return request({
    url,
    method: 'post',
    data,
  });
}

export function updateAudit(data) {
  return request({
    url,
    method: 'put',
    data,
  });
}

export function removeAudit(data) {
  return request({
    url,
    method: 'delete',
    data,
  });
}

export function exportAuditExcel(params) {
  return request({
    url: `${url}/export`,
    method: 'get',
    params,
    responseType: 'blob',
  });
}
