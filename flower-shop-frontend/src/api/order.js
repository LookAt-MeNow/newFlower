import request from '@/utils/request'

export function createOrder(data) {
  return request({
    url: '/v1/orders',
    method: 'post',
    data
  })
}

export function getOrderList(params) {
  return request({
    url: '/v1/orders',
    method: 'get',
    params
  })
}

export function getOrderDetail(id) {
  return request({
    url: `/v1/orders/${id}`,
    method: 'get'
  })
}

export function payOrder(orderNo) {
  return request({
    url: `/v1/orders/${orderNo}/pay`,
    method: 'post'
  })
}

export function cancelOrder(orderNo, data) {
  return request({
    url: `/v1/orders/${orderNo}/cancel`,
    method: 'post',
    data
  })
}

export function confirmOrder(orderNo) {
  return request({
    url: `/v1/orders/${orderNo}/confirm`,
    method: 'post'
  })
}

// 管理端接口
export function getAdminOrderList(params) {
  return request({
    url: '/v1/admin/orders',
    method: 'get',
    params
  })
}

export function shipOrder(orderNo, data) {
  return request({
    url: `/v1/admin/orders/${orderNo}/ship`,
    method: 'post',
    data
  })
}

export function getOrderStats(params) {
  return request({
    url: '/v1/admin/stats/orders',
    method: 'get',
    params
  })
}

export function getUserStats(params) {
  return request({
    url: '/v1/admin/stats/users',
    method: 'get',
    params
  })
}
