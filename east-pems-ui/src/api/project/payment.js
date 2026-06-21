import request from '../../utils/request';

const url = '/api/v1/payment';

export function getPayment(params) {
  return request({
    url,
    method: 'get',
    params,
  });
}

export function addPayment(data) {
  return request({
    url,
    method: 'post',
    data,
  });
}

export function updatePayment(data) {
  return request({
    url,
    method: 'put',
    data,
  });
}

export function removePayment(data) {
  return request({
    url,
    method: 'delete',
    data,
  });
}

export function exportPaymentExcel(params) {
  return request({
    url: `${url}/export`,
    method: 'get',
    params,
    responseType: 'blob',
  });
}
