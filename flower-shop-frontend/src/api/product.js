import request from '@/utils/request'

export function getCategories() {
  return request({
    url: '/v1/products/categories',
    method: 'get'
  })
}

export function getProductList(params) {
  return request({
    url: '/v1/products',
    method: 'get',
    params
  })
}

export function getProductDetail(id) {
  return request({
    url: `/v1/products/${id}`,
    method: 'get'
  })
}

export function getHotProducts(params) {
  return request({
    url: '/v1/products/hot',
    method: 'get',
    params
  })
}

// 管理端接口
export function createProduct(data) {
  return request({
    url: '/v1/admin/products',
    method: 'post',
    data
  })
}

export function updateProduct(id, data) {
  return request({
    url: `/v1/admin/products/${id}`,
    method: 'put',
    data
  })
}

export function deleteProduct(id) {
  return request({
    url: `/v1/admin/products/${id}`,
    method: 'delete'
  })
}

export function toggleProductStatus(id) {
  return request({
    url: `/v1/admin/products/${id}/toggle`,
    method: 'post'
  })
}

export function getProductStats(params) {
  return request({
    url: '/v1/admin/stats/products',
    method: 'get',
    params
  })
}
