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
            <div>
              <el-tag :type="getStatusType(order.status)">
                {{ getStatusText(order.status) }}
              </el-tag>
              <el-tag :type="order.payStatus === 1 ? 'success' : 'info'" class="ml-10">
                {{ order.payStatus === 1 ? '已支付' : '未支付' }}
              </el-tag>
            </div>
          </div>

          <div class="order-items">
            <h4>商品列表</h4>
            <el-table :data="order.orderItems" style="width: 100%">
              <el-table-column prop="productName" label="商品名称" />
              <el-table-column label="商品图片" width="80">
                <template #default="{ row }">
                  <el-image :src="row.image" fit="cover" style="width: 50px; height: 50px" />
                </template>
              </el-table-column>
              <el-table-column prop="price" label="单价" width="100">
                <template #default="{ row }">¥{{ row.price }}</template>
              </el-table-column>
              <el-table-column prop="quantity" label="数量" width="100" />
              <el-table-column prop="total" label="小计" width="100">
                <template #default="{ row }">¥{{ row.total }}</template>
              </el-table-column>
            </el-table>
          </div>

          <div class="order-address">
            <h4>收货信息</h4>
            <el-descriptions :column="2" border>
              <el-descriptions-item label="收货人">{{ order.receiverName }}</el-descriptions-item>
              <el-descriptions-item label="联系电话">{{ order.receiverPhone }}</el-descriptions-item>
              <el-descriptions-item :span="2" label="收货地址">
                {{ order.receiverAddress }}
              </el-descriptions-item>
              <el-descriptions-item v-if="order.postscript" :span="2" label="备注">
                {{ order.postscript }}
              </el-descriptions-item>
            </el-descriptions>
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

          <div class="order-actions" v-if="order.status === 1">
            <el-button type="success" @click="shipOrder">发货</el-button>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getOrderDetail, shipOrder } from '@/api/order'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const order = ref(null)

const fetchOrderDetail = async () => {
  loading.value = true
  try {
    const res = await getOrderDetail(route.params.orderNo)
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

const shipOrder = async () => {
  try {
    const { value } = await ElMessageBox.prompt('请输入快递单号', '发货', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^[a-zA-Z0-9]+$/,
      inputErrorMessage: '快递单号格式不正确',
      inputPlaceholder: '请输入快递单号',
      distinguishCancelAndClose: true
    })
    await shipOrder(order.value.orderNo, {
      expressCompany: '顺丰速运',
      expressNo: value
    })
    ElMessage.success('发货成功')
    fetchOrderDetail()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') {
      ElMessage.error('发货失败')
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
    }

    .order-address {
      margin-bottom: 20px;

      h4 {
        margin-bottom: 15px;
      }
    }

    .order-amount {
      margin-bottom: 20px;
      text-align: right;

      .amount-item {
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
    }
  }
}

.ml-10 {
  margin-left: 10px;
}
</style>
