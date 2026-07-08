import request from '@/utils/request'

export function login(code) {
  return request({
    url: '/v1/auth/login',
    method: 'post',
    data: { code }
  })
}

export function register(data) {
  return request({
    url: '/v1/auth/register',
    method: 'post',
    data
  })
}
