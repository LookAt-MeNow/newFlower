<template>
  <div class="profile">
    <div class="container">
      <div class="profile-header">
        <el-card>
          <div class="user-info">
            <el-avatar :size="80" :src="userStore.userInfo?.avatarUrl" />
            <div class="user-details">
              <h3>{{ userStore.userInfo?.nickname || '用户' }}</h3>
              <p>{{ userStore.userInfo?.phone || '未绑定手机号' }}</p>
            </div>
            <el-button @click="editProfile">编辑资料</el-button>
          </div>
        </el-card>
      </div>

      <div class="profile-menu mt-20">
        <el-card>
          <el-menu>
            <el-menu-item @click="$router.push('/addresses')">
              <el-icon><User /></el-icon>
              <span>收货地址管理</span>
            </el-menu-item>
            <el-menu-item @click="logout">
              <el-icon><SwitchButton /></el-icon>
              <span>退出登录</span>
            </el-menu-item>
          </el-menu>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useUserStore } from '@/store/user'
import { ElMessage, ElMessageBox } from 'element-plus'

const router = useRouter()
const userStore = useUserStore()

const editProfile = () => {
  ElMessage.info('编辑资料功能开发中')
}

const logout = async () => {
  try {
    await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
      type: 'warning'
    })
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}
</script>

<style lang="scss" scoped>
.profile {
  padding: 20px 0;

  .profile-header {
    .user-info {
      display: flex;
      align-items: center;
      gap: 20px;

      .user-details {
        flex: 1;

        h3 {
          margin-bottom: 8px;
        }

        p {
          color: #999;
        }
      }
    }
  }

  .profile-menu {
    .el-menu {
      border: none;
    }
  }
}
</style>
