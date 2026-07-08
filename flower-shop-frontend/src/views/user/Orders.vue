<template>
  <div class="orders">
    <div class="container">
      <h2 class="page-title">我的订单</h2>

      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <el-tab-pane label="全部" name="all" />
        <el-tab-pane label="待支付" name="0" />
        <el-tab-pane label="待发货" name="1" />
        <el-tab-pane label="已发货" name="2" />
        <el-tab-pane label="已完成" name="3" />
        <el-tab-pane label="已取消" name="4" />
      </el-tabs>

      <div v-if="loading" class="loading">
        <el-spinner />
      </div>

      <div v-else-if="orderList.length > 0" class="order-list">
        <el-card v-for="order in orderList" :key="order.id" class="order-card">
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
            <div v-for="item in order.orderItems" :key="item.id" class="order-item">
              <el-image :src="item.image" fit="cover" class="item-image" />
              <div class="item-info">
                <h4>{{ item.productName }}</h4>
                <p>¥{{ item.price }} × {{ item.quantity }}</p>
              </div>
            </div>
          </div>

          <div class="order-footer">
            <div class="order-amount">
              <span>共 {{ getTotalQuantity(order.orderItems) }} 件商品</span>
              <span class="total-price">实付金额：¥{{ order.totalAmount }}</span>
            </div>
            <div class="order-actions">
              <el-button v-if="order.status === 0" @click="cancelOrder(order)">取消订单</el-button>
              <el-button v-if="order.status === 0 || order.status === 1" type="primary" @click="viewOrder(order)">
                {{ order.status === 0 ? '去支付' : '查看订单' }}
              </el-button>
              <el-button v-if="order.status === 2" type="success" @click="confirmOrder(order)">确认收货</el-button>
              <el-button type="info" @click="viewOrder(order)">查看详情</el-button>
            </div>
          </div>
        </el-card>

        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          layout="total, prev, pager, next"
          @current-change="fetchOrders"
          class="pagination"
        />
      </div>

      <el-empty v-else description="暂无订单" />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getOrderList, cancelOrder, confirmOrder } from '@/api/order'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()

const activeTab = ref('all')
const loading = ref(false)
const orderList = ref([])
const pagination = ref({
  page: 1,
  pageSize: 10,
  total: 0
})

const fetchOrders = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.value.page,
      pageSize: pagination.value.pageSize
    }
    if (activeTab.value !== 'all') {
      params.status = activeTab.value
    }
    const res = await getOrderList(params)
    orderList.value = res.data?.list || []
    pagination.value.total = res.data?.total || 0
  } catch (error) {
    console.error('获取订单列表失败:', error)
  } finally {
    loading.value = false
  }
}

const handleTabChange = () => {
  pagination.value.page = 1
  fetchOrders()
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

const getTotalQuantity = (items) => {
  return items.reduce((sum, item) => sum + item.quantity, 0)
}

const viewOrder = (order) => {
  router.push(`/order/${order.id}`)
}

const cancelOrder = async (order) => {
  try {
    await ElMessageBox.confirm('确定要取消该订单吗？', '提示', {
      type: 'warning'
    })
    await cancelOrder(order.orderNo, { reason: '用户取消' })
    ElMessage.success('订单已取消')
    fetchOrders()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('取消失败')
    }
  }
}

const confirmOrder = async (order) => {
  try {
    await ElMessageBox.confirm('确认已收到商品吗？', '提示', {
      type: 'warning'
    })
    await confirmOrder(order.orderNo)
    ElMessage.success('感谢确认收货')
    fetchOrders()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

onMounted(() => {
  fetchOrders()
})
</script>

<style lang="scss" scoped>
.orders {
  padding: 20px 0;

  .page-title {
    margin-bottom: 20px;
  }

  .loading {
    display: flex;
    justify-content: center;
    padding: 50px;
  }

  .order-list {
    .order-card {
      margin-bottom: 20px;

      .order-header {
        display: flex;
        justify-content: space-between;
        padding-bottom: 15px;
        border-bottom: 1px solid #eee;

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
        padding: 20px 0;

        .order-item {
          display: flex;
          gap: 20px;
          padding: 10px 0;

          .item-image {
            width: 80px;
            height: 80px;
            border-radius: 8px;
          }

          .item-info {
            flex: 1;

            h4 {
              margin-bottom: 8px;
            }

            p {
              color: #666;
            }
          }
        }
      }

      .order-footer {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding-top: 15px;
        border-top: 1px solid #eee;

        .order-amount {
          display: flex;
          gap: 30px;

          .total-price {
            font-size: 20px;
            color: #f56c6c;
            font-weight: bold;
          }
        }

        .order-actions {
          display: flex;
          gap: 10px;
        }
      }
    }

    .pagination {
      display: flex;
      justify-content: center;
      margin-top: 30px;
    }
  }
}
</style>
