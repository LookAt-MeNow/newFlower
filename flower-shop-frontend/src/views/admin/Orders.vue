<template>
  <div class="admin-orders">
    <el-card>
      <div class="filter-section">
        <el-select v-model="filterParams.status" placeholder="订单状态" clearable @change="fetchOrders">
          <el-option label="全部" value="" />
          <el-option label="待支付" value="0" />
          <el-option label="待发货" value="1" />
          <el-option label="已发货" value="2" />
          <el-option label="已完成" value="3" />
          <el-option label="已取消" value="4" />
        </el-select>

        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          @change="fetchOrders"
        />

        <el-input
          v-model="filterParams.orderNo"
          placeholder="搜索订单号"
          clearable
          @clear="fetchOrders"
          @keyup.enter="fetchOrders"
        >
          <template #append>
            <el-button @click="fetchOrders">搜索</el-button>
          </template>
        </el-input>
      </div>

      <el-table
        v-loading="loading"
        :data="orderList"
        style="width: 100%"
      >
        <el-table-column prop="orderNo" label="订单号" width="180" />
        <el-table-column label="用户信息" width="150">
          <template #default="{ row }">
            <div>{{ row.receiverName }}</div>
            <div class="text-gray">{{ row.receiverPhone }}</div>
          </template>
        </el-table-column>
        <el-table-column prop="totalAmount" label="订单金额" width="120">
          <template #default="{ row }">
            ¥{{ row.totalAmount }}
          </template>
        </el-table-column>
        <el-table-column label="订单状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="支付状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.payStatus === 1 ? 'success' : 'info'">
              {{ row.payStatus === 1 ? '已支付' : '未支付' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="viewOrder(row)">查看</el-button>
            <el-button
              v-if="row.status === 1"
              type="success"
              size="small"
              @click="shipOrder(row)"
            >
              发货
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        layout="total, prev, pager, next"
        @current-change="fetchOrders"
        class="pagination"
      />
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getAdminOrderList, shipOrder } from '@/api/order'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'

const router = useRouter()
const loading = ref(false)
const filterParams = reactive({
  status: '',
  orderNo: ''
})
const dateRange = ref(null)
const orderList = ref([])
const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

const fetchOrders = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      pageSize: pagination.pageSize,
      ...filterParams
    }
    if (dateRange.value && dateRange.value.length === 2) {
      params.startTime = dayjs(dateRange.value[0]).format('YYYY-MM-DD')
      params.endTime = dayjs(dateRange.value[1]).format('YYYY-MM-DD')
    }
    const res = await getAdminOrderList(params)
    orderList.value = res.data?.list || []
    pagination.total = res.data?.total || 0
  } catch (error) {
    console.error('获取订单列表失败:', error)
  } finally {
    loading.value = false
  }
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

const viewOrder = (row) => {
  router.push(`/admin/order/${row.orderNo}`)
}

const shipOrder = async (row) => {
  try {
    const { value } = await ElMessageBox.prompt('请输入快递单号', '发货', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputPattern: /^[a-zA-Z0-9]+$/,
      inputErrorMessage: '快递单号格式不正确',
      inputPlaceholder: '请输入快递单号',
      distinguishCancelAndClose: true
    })
    await shipOrder(row.orderNo, {
      expressCompany: '顺丰速运',
      expressNo: value
    })
    ElMessage.success('发货成功')
    fetchOrders()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') {
      ElMessage.error('发货失败')
    }
  }
}

onMounted(() => {
  fetchOrders()
})
</script>

<style lang="scss" scoped>
.admin-orders {
  .filter-section {
    display: flex;
    gap: 15px;
    margin-bottom: 20px;

    .el-select,
    .el-date-picker,
    .el-input {
      flex: 1;
      max-width: 250px;
    }
  }

  .pagination {
    margin-top: 20px;
    display: flex;
    justify-content: center;
  }

  .text-gray {
    color: #909399;
    font-size: 12px;
  }
}
</style>
