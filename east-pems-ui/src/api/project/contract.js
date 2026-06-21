import request from '../../utils/request';

const url = '/api/v1/contract';

export function getContract(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function getContractByProject(projectId) {
  return request({
    url: `${url}/project/${projectId}`,
    method: 'get',
  });
}

export function addContract(data) {
  return request({
    url,
    method: 'post',
    data,
  });
}

export function updateContract(data) {
  return request({
    url,
    method: 'put',
    data,
  });
}

export function removeContract(data) {
  return request({
    url,
    method: 'delete',
    data,
  });
}

export function exportContractExcel(params) {
  return request({
    url: `${url}/export`,
    method: 'get',
    params,
    responseType: 'blob',
  });
}
