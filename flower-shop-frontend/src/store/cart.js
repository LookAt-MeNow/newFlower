import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getCartList, addToCart, updateCartQuantity, removeFromCart, clearCart } from '@/api/cart'

export const useCartStore = defineStore('cart', () => {
  const items = ref([])
  const totalCount = ref(0)

  const cartCount = computed(() => {
    return totalCount.value
  })

  const cartTotalAmount = computed(() => {
    return items.value.reduce((sum, item) => sum + item.price * item.quantity, 0)
  })

  async function fetchCart() {
    try {
      const res = await getCartList()
      items.value = res.data || []
      totalCount.value = items.value.reduce((sum, item) => sum + item.quantity, 0)
    } catch (error) {
      console.error('获取购物车失败:', error)
    }
  }

  async function updateCartCount() {
    try {
      const res = await getCartCount()
      totalCount.value = res.data.count || 0
    } catch (error) {
      console.error('获取购物车数量失败:', error)
    }
  }

  async function add(product, quantity = 1) {
    try {
      await addToCart({ productId: product.id, quantity })
      await fetchCart()
      return true
    } catch (error) {
      return false
    }
  }

  async function update(productId, quantity) {
    try {
      await updateCartQuantity(productId, { quantity })
      await fetchCart()
      return true
    } catch (error) {
      return false
    }
  }

  async function remove(productId) {
    try {
      await removeFromCart(productId)
      await fetchCart()
      return true
    } catch (error) {
      return false
    }
  }

  async function clear() {
    try {
      await clearCart()
      items.value = []
      totalCount.value = 0
      return true
    } catch (error) {
      return false
    }
  }

  return {
    items,
    totalCount,
    cartCount,
    cartTotalAmount,
    fetchCart,
    updateCartCount,
    add,
    update,
    remove,
    clear
  }
})
