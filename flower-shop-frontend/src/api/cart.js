import request from '@/utils/request'

export function getCartList() {
  return request({
    url: '/v1/cart',
    method: 'get'
  })
}

export function getCartCount() {
  return request({
    url: '/v1/cart/count',
    method: 'get'
  })
}

export function addToCart(data) {
  return request({
    url: '/v1/cart',
    method: 'post',
    data
  })
}

export function updateCartQuantity(productId, data) {
  return request({
    url: `/v1/cart/quantity?productId=${productId}`,
    method: 'put',
    data
  })
}

export function removeFromCart(productId) {
  return request({
    url: `/v1/cart/${productId}`,
    method: 'delete'
  })
}

export function clearCart() {
  return request({
    url: '/v1/cart/clear',
    method: 'post'
  })
}
