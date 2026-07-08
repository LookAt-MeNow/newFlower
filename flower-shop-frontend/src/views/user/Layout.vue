<template>
  <div class="user-layout">
    <!-- 顶部导航 -->
    <el-header class="header">
      <div class="container header-content">
        <div class="logo" @click="$router.push('/')">
          <el-icon><Flower /></el-icon>
          <span>花语坊</span>
        </div>
        <el-menu
          mode="horizontal"
          :default-active="activeMenu"
          @select="handleMenuSelect"
        >
          <el-menu-item index="/">首页</el-menu-item>
          <el-menu-item index="/products">商品</el-menu-item>
          <el-menu-item index="/cart">
            <el-icon><ShoppingCart /></el-icon>
            <span>购物车</span>
            <el-badge :value="cartCount" :hidden="cartCount === 0" class="cart-badge" />
          </el-menu-item>
          <el-menu-item index="/orders" v-if="isLoggedIn">我的订单</el-menu-item>
          <el-menu-item index="/profile" v-if="isLoggedIn">个人中心</el-menu-item>
        </el-menu>
        <div class="header-actions">
          <template v-if="isLoggedIn">
            <el-dropdown @command="handleCommand">
              <span class="user-info">
                <el-avatar :size="32" :src="userAvatar" />
                <span class="nickname">{{ userName }}</span>
                <el-icon><ArrowDown /></el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                  <el-dropdown-item command="orders">我的订单</el-dropdown-item>
                  <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
          <template v-else>
            <el-button type="primary" @click="$router.push('/login')">登录</el-button>
          </template>
        </div>
      </div>
    </el-header>

    <!-- 主内容区 -->
    <el-main class="main">
      <router-view v-slot="{ Component }">
        <transition name="fade" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </el-main>

    <!-- 底部 -->
    <el-footer class="footer">
      <div class="container">
        <p>© 2024 花语坊 - 专业花卉销售平台</p>
        <p>服务热线：400-888-8888 | 邮箱：service@huayufang.com</p>
      </div>
    </el-footer>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/store/user'
import { useCartStore } from '@/store/cart'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const cartStore = useCartStore()

const activeMenu = computed(() => {
  const path = route.path
  if (path.startsWith('/product')) return '/products'
  if (path.startsWith('/order')) return '/orders'
  if (path.startsWith('/address')) return '/profile'
  return path
})

const isLoggedIn = computed(() => userStore.isLoggedIn)
const userName = computed(() => userStore.userInfo?.nickname || '用户')
const userAvatar = computed(() => userStore.userInfo?.avatarUrl || '')
const cartCount = computed(() => cartStore.cartCount)

const handleMenuSelect = (index) => {
  router.push(index)
}

const handleCommand = (command) => {
  if (command === 'logout') {
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/')
  } else if (command === 'profile') {
    router.push('/profile')
  } else if (command === 'orders') {
    router.push('/orders')
  }
}
</script>

<style lang="scss" scoped>
.user-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  background: #fff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  position: sticky;
  top: 0;
  z-index: 100;

  .header-content {
    display: flex;
    align-items: center;
    height: 60px;
  }

  .logo {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 24px;
    font-weight: bold;
    color: #67c23a;
    cursor: pointer;
    margin-right: 40px;

    .el-icon {
      font-size: 28px;
    }
  }

  :deep(.el-menu) {
    border-bottom: none;
    flex: 1;

    .el-menu-item {
      font-size: 16px;

      .cart-badge {
        margin-left: 4px;
      }
    }
  }

  .header-actions {
    .user-info {
      display: flex;
      align-items: center;
      gap: 8px;
      cursor: pointer;

      .nickname {
        font-size: 14px;
      }
    }
  }
}

.main {
  flex: 1;
  background: #f5f5f5;
  padding: 20px;
}

.footer {
  background: #333;
  color: #fff;
  text-align: center;
  padding: 30px 0;

  p {
    margin: 5px 0;
    font-size: 14px;
  }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
