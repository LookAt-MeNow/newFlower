<template>
  <div class="cart">
    <div class="container">
      <h2 class="page-title">购物车</h2>

      <div v-if="loading" class="loading">
        <el-spinner />
      </div>

      <div v-else-if="cartItems.length > 0" class="cart-content">
        <el-card class="cart-items">
          <div v-for="item in cartItems" :key="item.id" class="cart-item">
            <el-checkbox
              v-model="item.selected"
              @change="handleSelectChange(item)"
            />
            <div class="item-info">
              <el-image :src="item.image" fit="cover" class="item-image" />
              <div class="item-details">
                <h4 class="item-name">{{ item.productName }}</h4>
                <p class="item-price">¥{{ item.price }}</p>
              </div>
            </div>
            <div class="item-quantity">
              <el-input-number
                v-model="item.quantity"
                :min="1"
                :max="item.stock"
                @change="updateQuantity(item)"
              />
            </div>
            <div class="item-total">
              <span class="total-price">¥{{ (item.price * item.quantity).toFixed(2) }}</span>
            </div>
            <div class="item-actions">
              <el-button type="danger" plain @click="removeItem(item)">删除</el-button>
            </div>
          </div>
        </el-card>

        <el-card class="cart-footer">
          <div class="footer-left">
            <el-checkbox
              v-model="selectAll"
              @change="handleSelectAll"
            >
              全选
            </el-checkbox>
            <el-button type="danger" plain @click="clearSelected">删除选中</el-button>
          </div>
          <div class="footer-right">
            <div class="total-info">
              <span>合计：</span>
              <span class="total-amount">¥{{ totalAmount.toFixed(2) }}</span>
            </div>
            <el-button type="primary" size="large" @click="goToCheckout">
              去结算 ({{ selectedCount }})
            </el-button>
          </div>
        </el-card>
      </div>

      <el-empty v-else description="购物车是空的" />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCartStore } from '@/store/cart'
import { ElMessage, ElMessageBox } from 'element-plus'

const router = useRouter()
const cartStore = useCartStore()

const loading = ref(false)
const cartItems = ref([])
const selectedItems = ref(new Set())

const selectAll = computed({
  get: () => cartItems.value.length > 0 && cartItems.value.every(item => item.selected),
  set: (val) => {
    cartItems.value.forEach(item => item.selected = val)
  }
})

const selectedCount = computed(() => {
  return cartItems.value.filter(item => item.selected).length
})

const totalAmount = computed(() => {
  return cartItems.value
    .filter(item => item.selected)
    .reduce((sum, item) => sum + item.price * item.quantity, 0)
})

const fetchCart = async () => {
  loading.value = true
  try {
    await cartStore.fetchCart()
    cartItems.value = cartStore.items.map(item => ({
      ...item,
      selected: selectedItems.value.has(item.id)
    }))
  } catch (error) {
    console.error('获取购物车失败:', error)
  } finally {
    loading.value = false
  }
}

const handleSelectChange = (item) => {
  if (item.selected) {
    selectedItems.value.add(item.id)
  } else {
    selectedItems.value.delete(item.id)
  }
}

const handleSelectAll = (val) => {
  if (val) {
    cartItems.value.forEach(item => selectedItems.value.add(item.id))
  } else {
    selectedItems.value.clear()
  }
  cartItems.value.forEach(item => item.selected = val)
}

const updateQuantity = async (item) => {
  try {
    await cartStore.update(item.productId, item.quantity)
    ElMessage.success('数量已更新')
  } catch (error) {
    ElMessage.error('更新失败')
    fetchCart()
  }
}

const removeItem = async (item) => {
  try {
    await ElMessageBox.confirm('确定要删除该商品吗？', '提示', {
      type: 'warning'
    })
    await cartStore.remove(item.productId)
    ElMessage.success('删除成功')
    fetchCart()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const clearSelected = async () => {
  const selected = cartItems.value.filter(item => item.selected)
  if (selected.length === 0) {
    ElMessage.warning('请先选择商品')
    return
  }

  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selected.length} 件商品吗？`, '提示', {
      type: 'warning'
    })
    for (const item of selected) {
      await cartStore.remove(item.productId)
    }
    ElMessage.success('删除成功')
    fetchCart()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const goToCheckout = () => {
  const selectedProducts = cartItems.value
    .filter(item => item.selected)
    .map(item => ({ productId: item.productId, quantity: item.quantity }))

  if (selectedProducts.length === 0) {
    ElMessage.warning('请选择商品')
    return
  }

  router.push({
    path: '/orders',
    query: {
      checkout: 'true',
      products: JSON.stringify(selectedProducts)
    }
  })
}

onMounted(() => {
  fetchCart()
})
</script>

<style lang="scss" scoped>
.cart {
  padding: 20px 0;

  .page-title {
    margin-bottom: 20px;
  }

  .loading {
    display: flex;
    justify-content: center;
    padding: 50px;
  }

  .cart-content {
    .cart-items {
      margin-bottom: 20px;

      .cart-item {
        display: flex;
        align-items: center;
        padding: 20px 0;
        border-bottom: 1px solid #eee;

        &:last-child {
          border-bottom: none;
        }

        .item-info {
          flex: 1;
          display: flex;
          gap: 20px;
          margin-left: 20px;

          .item-image {
            width: 100px;
            height: 100px;
            border-radius: 8px;
          }

          .item-details {
            flex: 1;

            .item-name {
              font-size: 16px;
              margin-bottom: 10px;
            }

            .item-price {
              font-size: 20px;
              color: #f56c6c;
              font-weight: bold;
            }
          }
        }

        .item-quantity {
          width: 150px;
        }

        .item-total {
          width: 150px;
          text-align: center;

          .total-price {
            font-size: 18px;
            color: #f56c6c;
            font-weight: bold;
          }
        }

        .item-actions {
          width: 100px;
        }
      }
    }

    .cart-footer {
      .footer-left,
      .footer-right {
        display: flex;
        align-items: center;
        gap: 20px;
      }

      .footer-left {
        float: left;
      }

      .footer-right {
        float: right;

        .total-info {
          font-size: 16px;

          .total-amount {
            font-size: 24px;
            color: #f56c6c;
            font-weight: bold;
            margin-left: 10px;
          }
        }
      }
    }
  }
}
</style>
