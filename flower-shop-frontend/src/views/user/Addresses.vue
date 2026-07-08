<template>
  <div class="addresses">
    <div class="container">
      <div class="page-header">
        <h2 class="page-title">收货地址</h2>
        <el-button type="primary" @click="goToAdd">
          <el-icon><Plus /></el-icon>
          新增地址
        </el-button>
      </div>

      <div v-if="loading" class="loading">
        <el-spinner />
      </div>

      <div v-else-if="addressList.length > 0" class="address-list">
        <el-card
          v-for="address in addressList"
          :key="address.id"
          :class="{ 'is-default': address.isDefault }"
          @click="selectAddress(address)"
        >
          <div class="address-content">
            <div class="address-info">
              <div class="contact">
                <span class="name">{{ address.contactName }}</span>
                <span class="phone">{{ address.phone }}</span>
                <el-tag v-if="address.isDefault" size="small" type="success">默认</el-tag>
              </div>
              <div class="detail">
                <el-icon><Location /></el-icon>
                <span>{{ address.province }}{{ address.city }}{{ address.district }}{{ address.detail }}</span>
              </div>
            </div>
            <div class="address-actions">
              <el-button type="primary" size="small" @click.stop="editAddress(address)">编辑</el-button>
              <el-button type="danger" size="small" @click.stop="deleteAddress(address)">删除</el-button>
            </div>
          </div>
        </el-card>
      </div>

      <el-empty v-else description="暂无收货地址" />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getAddressList, deleteAddress } from '@/api/user'
import { ElMessage, ElMessageBox } from 'element-plus'

const router = useRouter()
const loading = ref(false)
const addressList = ref([])

const fetchAddresses = async () => {
  loading.value = true
  try {
    const res = await getAddressList()
    addressList.value = res.data || []
  } catch (error) {
    console.error('获取地址列表失败:', error)
  } finally {
    loading.value = false
  }
}

const goToAdd = () => {
  router.push('/address')
}

const editAddress = (address) => {
  router.push(`/address/${address.id}`)
}

const deleteAddress = async (address) => {
  try {
    await ElMessageBox.confirm('确定要删除该地址吗？', '提示', {
      type: 'warning'
    })
    await deleteAddress(address.id)
    ElMessage.success('删除成功')
    fetchAddresses()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const selectAddress = (address) => {
  // 如果是从订单页面跳转来的，可以选择地址后返回
  if (route.query.from === 'order') {
    ElMessage.success('地址已选择')
    router.back()
  }
}

onMounted(() => {
  fetchAddresses()
})
</script>

<style lang="scss" scoped>
.addresses {
  padding: 20px 0;

  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
  }

  .loading {
    display: flex;
    justify-content: center;
    padding: 50px;
  }

  .address-list {
    .address-card {
      margin-bottom: 15px;
      cursor: pointer;
      transition: all 0.3s;

      &:hover {
        box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
      }

      &.is-default {
        border: 2px solid #67c23a;
      }

      .address-content {
        display: flex;
        justify-content: space-between;
        align-items: center;

        .address-info {
          flex: 1;

          .contact {
            margin-bottom: 10px;

            .name {
              font-size: 16px;
              font-weight: 500;
              margin-right: 10px;
            }

            .phone {
              color: #666;
              margin-right: 10px;
            }
          }

          .detail {
            display: flex;
            align-items: flex-start;
            gap: 8px;
            color: #666;
            font-size: 14px;

            .el-icon {
              margin-top: 2px;
            }
          }
        }

        .address-actions {
          display: flex;
          gap: 10px;
        }
      }
    }
  }
}
</style>
