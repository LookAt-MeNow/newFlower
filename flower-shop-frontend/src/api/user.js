import request from '@/utils/request'

export function getProfile() {
  return request({
    url: '/v1/user/profile',
    method: 'get'
  })
}

export function updateProfile(data) {
  return request({
    url: '/v1/user/profile',
    method: 'put',
    data
  })
}

export function bindPhone(data) {
  return request({
    url: '/v1/user/bind-phone',
    method: 'post',
    data
  })
}

export function getAddressList() {
  return request({
    url: '/v1/user/addresses',
    method: 'get'
  })
}

export function createAddress(data) {
  return request({
    url: '/v1/user/addresses',
    method: 'post',
    data
  })
}

export function updateAddress(id, data) {
  return request({
    url: `/v1/user/addresses/${id}`,
    method: 'put',
    data
  })
}

export function deleteAddress(id) {
  return request({
    url: `/v1/user/addresses/${id}`,
    method: 'delete'
  })
}
