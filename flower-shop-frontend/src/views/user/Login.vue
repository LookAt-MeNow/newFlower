<template>
  <div class="login-page">
    <div class="login-container">
      <el-card class="login-card">
        <template #header>
          <div class="card-header">
            <el-icon class="logo-icon"><Flower /></el-icon>
            <h2>花语坊</h2>
          </div>
        </template>

        <el-form ref="formRef" :model="loginForm" :rules="rules" @submit.prevent="handleLogin">
          <el-form-item prop="code">
            <el-input
              v-model="loginForm.code"
              placeholder="请输入微信授权码"
              size="large"
            >
              <template #prefix>
                <el-icon><User /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item>
            <el-button
              type="primary"
              size="large"
              :loading="loading"
              style="width: 100%"
              @click="handleLogin"
            >
              登录
            </el-button>
          </el-form-item>

          <div class="login-tip">
            <p>提示：实际使用中，点击登录会调用微信授权</p>
            <p>测试时可直接输入任意代码登录</p>
          </div>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/store/user'
import { login } from '@/api/auth'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const formRef = ref(null)
const loading = ref(false)
const loginForm = reactive({
  code: ''
})

const rules = {
  code: [
    { required: true, message: '请输入授权码', trigger: 'blur' }
  ]
}

const handleLogin = async () => {
  if (!loginForm.code) {
    ElMessage.warning('请输入授权码')
    return
  }

  loading.value = true
  try {
    const res = await login({ code: loginForm.code })
    userStore.setToken(res.data.token)
    userStore.setUserInfo(res.data.user)
    ElMessage.success('登录成功')

    const redirect = route.query.redirect || '/'
    router.push(redirect)
  } catch (error) {
    console.error('登录失败:', error)
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-container {
  width: 100%;
  max-width: 400px;
  padding: 20px;
}

.login-card {
  .card-header {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;

    .logo-icon {
      font-size: 32px;
      color: #67c23a;
    }

    h2 {
      margin: 0;
      color: #333;
    }
  }

  .login-tip {
    margin-top: 20px;
    padding: 15px;
    background: #f5f7fa;
    border-radius: 8px;
    font-size: 12px;
    color: #666;

    p {
      margin: 5px 0;
    }
  }
}
</style>
