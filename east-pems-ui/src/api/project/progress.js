import request from '../../utils/request';

const url = '/api/v1/progress';

export function getProgress(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function getProgressByProject(projectId) {
  return request({
    url: `${url}/project/${projectId}`,
    method: 'get',
  });
}

export function addProgress(data) {
  return request({
    url,
    method: 'post',
    data,
  });
}

export function updateProgress(data) {
  return request({
    url,
    method: 'put',
    data,
  });
}

export function removeProgress(data) {
  return request({
    url,
    method: 'delete',
    data,
  });
}
