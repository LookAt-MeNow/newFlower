import request from '@/utils/request'

export function getUserList(params) {
  return request({
    url: '/v1/admin/users',
    method: 'get',
    params
  })
}

export function updateUserStatus(id, data) {
  return request({
    url: `/v1/admin/users/${id}/status`,
    method: 'put',
    data
  })
}

export function getDashboardStats() {
  return request({
    url: '/v1/admin/stats/dashboard',
    method: 'get'
  })
}
