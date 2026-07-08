<template>
  <div class="dashboard">
    <!-- 数据统计卡片 -->
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #409eff">
              <el-icon><ShoppingCart /></el-icon>
            </div>
            <div class="stat-info">
              <p class="stat-label">总订单数</p>
              <p class="stat-value">{{ stats.totalOrders || 0 }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #67c23a">
              <el-icon><Money /></el-icon>
            </div>
            <div class="stat-info">
              <p class="stat-label">总销售额</p>
              <p class="stat-value">¥{{ stats.totalAmount || 0 }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #e6a23c">
              <el-icon><Goods /></el-icon>
            </div>
            <div class="stat-info">
              <p class="stat-label">商品总数</p>
              <p class="stat-value">{{ stats.totalProducts || 0 }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background: #f56c6c">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <p class="stat-label">用户总数</p>
              <p class="stat-value">{{ stats.totalUsers || 0 }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 订单状态分布 -->
    <el-row :gutter="20" class="mt-20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>订单状态分布</span>
            </div>
          </template>
          <div class="order-status">
            <el-descriptions :column="2" border>
              <el-descriptions-item label="待支付">{{ orderStats.pending || 0 }}</el-descriptions-item>
              <el-descriptions-item label="待发货">{{ orderStats.shipping || 0 }}</el-descriptions-item>
              <el-descriptions-item label="已发货">{{ orderStats.shipped || 0 }}</el-descriptions-item>
              <el-descriptions-item label="已完成">{{ orderStats.completed || 0 }}</el-descriptions-item>
            </el-descriptions>
          </div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>热销商品 TOP5</span>
            </div>
          </template>
          <el-table :data="hotProducts" style="width: 100%">
            <el-table-column type="index" label="排名" width="60" />
            <el-table-column prop="name" label="商品名称" />
            <el-table-column prop="sales" label="销量" width="100" />
            <el-table-column prop="price" label="价格" width="100">
              <template #default="{ row }">
                ¥{{ row.price }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getOrderStats, getProductStats } from '@/api/order'
import { getHotProducts } from '@/api/product'

const stats = ref({
  totalOrders: 0,
  totalAmount: 0,
  totalProducts: 0,
  totalUsers: 0
})

const orderStats = ref({
  pending: 0,
  shipping: 0,
  shipped: 0,
  completed: 0
})

const hotProducts = ref([])

const fetchStats = async () => {
  try {
    const [orderRes, productRes] = await Promise.all([
      getOrderStats({ startTime: '2024-01-01', endTime: '2024-12-31' }),
      getProductStats()
    ])
    stats.value.totalOrders = orderRes.data?.totalOrders || 0
    stats.value.totalAmount = orderRes.data?.totalAmount || 0
    stats.value.totalProducts = productRes.data?.totalProducts || 0
    stats.value.totalUsers = productRes.data?.totalUsers || 0
  } catch (error) {
    console.error('获取统计数据失败:', error)
  }
}

const fetchOrderStats = async () => {
  try {
    const res = await getOrderStats({})
    orderStats.value = res.data || {}
  } catch (error) {
    console.error('获取订单统计失败:', error)
  }
}

const fetchHotProducts = async () => {
  try {
    const res = await getHotProducts({ limit: 5 })
    hotProducts.value = res.data?.list || []
  } catch (error) {
    console.error('获取热销商品失败:', error)
  }
}

onMounted(() => {
  fetchStats()
  fetchOrderStats()
  fetchHotProducts()
})
</script>

<style lang="scss" scoped>
.dashboard {
  .stat-card {
    .stat-content {
      display: flex;
      align-items: center;
      gap: 20px;

      .stat-icon {
        width: 60px;
        height: 60px;
        border-radius: 8px;
        display: flex;
        align-items: center;
        justify-content: center;

        .el-icon {
          font-size: 30px;
          color: #fff;
        }
      }

      .stat-info {
        flex: 1;

        .stat-label {
          font-size: 14px;
          color: #909399;
          margin-bottom: 8px;
        }

        .stat-value {
          font-size: 24px;
          font-weight: bold;
          color: #303133;
        }
      }
    }
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
