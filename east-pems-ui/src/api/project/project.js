import request from '../../utils/request';

const url = '/api/v1/project';

export function getProject(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function addProject(data) {
  return request({
    url,
    method: 'post',
    data,
  });
}

export function updateProject(data) {
  return request({
    url,
    method: 'put',
    data,
  });
}

export function removeProject(data) {
  return request({
    url,
    method: 'delete',
    data,
  });
}

/**
 * 远程搜索单位名称（聚合字典与历史工程/合同数据）。
 */
export function searchOrgNames(params) {
  return request({
    url: `${url}/org/search`,
    method: 'get',
    params,
  });
}

export function getProjectDashboard() {
  return request({
    url: `${url}/dashboard`,
    method: 'get',
  });
}

export function getProjectSummary(projectId) {
  return request({
    url: `${url}/${projectId}/summary`,
    method: 'get',
  });
}

export function exportProjectExcel(params) {
  return request({
    url: `${url}/export`,
    method: 'get',
    params,
    responseType: 'blob',
  });
}

export function exportPaymentExcel(params) {
  return request({
    url: '/api/v1/payment/export',
    method: 'get',
    params,
    responseType: 'blob',
  });
}
