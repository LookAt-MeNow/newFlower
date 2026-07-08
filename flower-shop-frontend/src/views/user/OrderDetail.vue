<template>
  <div class="order-detail">
    <div class="container">
      <el-button @click="$router.back()" class="mb-20">
        <el-icon><ArrowLeft /></el-icon>
        返回
      </el-button>

      <div v-if="loading" class="loading">
        <el-spinner />
      </div>

      <div v-else-if="order" class="detail-content">
        <el-card>
          <div class="order-header">
            <div class="order-info">
              <span>订单号：{{ order.orderNo }}</span>
              <span class="order-time">{{ formatDate(order.createdAt) }}</span>
            </div>
            <el-tag :type="getStatusType(order.status)">
              {{ getStatusText(order.status) }}
            </el-tag>
          </div>

          <div class="order-items">
            <h4>商品列表</h4>
            <div v-for="item in order.orderItems" :key="item.id" class="order-item">
              <el-image :src="item.image" fit="cover" class="item-image" />
              <div class="item-info">
                <h5>{{ item.productName }}</h5>
                <p>单价：¥{{ item.price }}</p>
                <p>数量：{{ item.quantity }}</p>
              </div>
              <div class="item-total">
                <span>¥{{ item.total }}</span>
              </div>
            </div>
          </div>

          <div class="order-address">
            <h4>收货信息</h4>
            <p>收货人：{{ order.receiverName }}</p>
            <p>联系电话：{{ order.receiverPhone }}</p>
            <p>收货地址：{{ order.receiverAddress }}</p>
            <p v-if="order.postscript">备注：{{ order.postscript }}</p>
          </div>

          <div class="order-amount">
            <div class="amount-item">
              <span>商品总额：</span>
              <span>¥{{ order.totalAmount }}</span>
            </div>
            <div class="amount-item total">
              <span>实付金额：</span>
              <span>¥{{ order.totalAmount }}</span>
            </div>
          </div>

          <div class="order-actions" v-if="order.status === 0 || order.status === 1">
            <el-button v-if="order.status === 0" type="danger" @click="cancelOrder">取消订单</el-button>
            <el-button v-if="order.status === 0" type="primary" @click="payOrder">去支付</el-button>
            <el-button v-if="order.status === 1" type="success" @click="confirmOrder">确认收货</el-button>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getOrderDetail, payOrder, cancelOrder, confirmOrder } from '@/api/order'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const order = ref(null)

const fetchOrderDetail = async () => {
  loading.value = true
  try {
    const res = await getOrderDetail(route.params.id)
    order.value = res.data
  } catch (error) {
    console.error('获取订单详情失败:', error)
    ElMessage.error('订单不存在')
  } finally {
    loading.value = false
  }
}

const formatDate = (date) => {
  return dayjs(date).format('YYYY-MM-DD HH:mm:ss')
}

const getStatusText = (status) => {
  const statusMap = {
    0: '待支付',
    1: '待发货',
    2: '已发货',
    3: '已完成',
    4: '已取消'
  }
  return statusMap[status] || '未知'
}

const getStatusType = (status) => {
  const typeMap = {
    0: 'warning',
    1: 'primary',
    2: 'success',
    3: 'success',
    4: 'info'
  }
  return typeMap[status] || 'info'
}

const payOrder = async () => {
  try {
    const res = await payOrder(order.value.orderNo)
    ElMessage.success('支付成功')
    fetchOrderDetail()
  } catch (error) {
    ElMessage.error('支付失败')
  }
}

const cancelOrder = async () => {
  try {
    await ElMessageBox.confirm('确定要取消该订单吗？', '提示', {
      type: 'warning'
    })
    await cancelOrder(order.value.orderNo, { reason: '用户取消' })
    ElMessage.success('订单已取消')
    fetchOrderDetail()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('取消失败')
    }
  }
}

const confirmOrder = async () => {
  try {
    await ElMessageBox.confirm('确认已收到商品吗？', '提示', {
      type: 'warning'
    })
    await confirmOrder(order.value.orderNo)
    ElMessage.success('感谢确认收货')
    fetchOrderDetail()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

onMounted(() => {
  fetchOrderDetail()
})
</script>

<style lang="scss" scoped>
.order-detail {
  padding: 20px 0;

  .loading {
    display: flex;
    justify-content: center;
    padding: 50px;
  }

  .detail-content {
    .order-header {
      display: flex;
      justify-content: space-between;
      padding-bottom: 15px;
      border-bottom: 1px solid #eee;
      margin-bottom: 20px;

      .order-info {
        display: flex;
        gap: 20px;
        color: #666;

        .order-time {
          color: #999;
        }
      }
    }

    .order-items {
      margin-bottom: 20px;

      h4 {
        margin-bottom: 15px;
      }

      .order-item {
        display: flex;
        align-items: center;
        gap: 20px;
        padding: 15px 0;
        border-bottom: 1px solid #f5f5f5;

        .item-image {
          width: 80px;
          height: 80px;
          border-radius: 8px;
        }

        .item-info {
          flex: 1;

          h5 {
            margin-bottom: 8px;
          }

          p {
            color: #666;
            font-size: 14px;
            margin: 4px 0;
          }
        }

        .item-total {
          font-size: 18px;
          color: #f56c6c;
          font-weight: bold;
        }
      }
    }

    .order-address {
      margin-bottom: 20px;
      padding: 15px;
      background: #f9fafc;
      border-radius: 8px;

      h4 {
        margin-bottom: 10px;
      }

      p {
        margin: 8px 0;
        color: #666;
      }
    }

    .order-amount {
      margin-bottom: 20px;

      .amount-item {
        display: flex;
        justify-content: flex-end;
        gap: 10px;
        margin: 8px 0;

        &.total {
          font-size: 20px;
          font-weight: bold;
          color: #f56c6c;
        }
      }
    }

    .order-actions {
      display: flex;
      justify-content: flex-end;
      gap: 10px;
    }
  }
}
</style>
