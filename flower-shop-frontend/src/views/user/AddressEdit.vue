<template>
  <div class="address-edit">
    <div class="container">
      <el-card>
        <el-form
          ref="formRef"
          :model="addressForm"
          :rules="rules"
          label-width="100px"
        >
          <el-form-item label="联系人" prop="contactName">
            <el-input v-model="addressForm.contactName" placeholder="请输入联系人姓名" />
          </el-form-item>

          <el-form-item label="联系电话" prop="phone">
            <el-input v-model="addressForm.phone" placeholder="请输入联系电话" />
          </el-form-item>

          <el-form-item label="所在地区" prop="region">
            <el-cascader
              v-model="addressForm.region"
              :options="regionOptions"
              placeholder="请选择省市区"
              style="width: 100%"
            />
          </el-form-item>

          <el-form-item label="详细地址" prop="detail">
            <el-input
              v-model="addressForm.detail"
              type="textarea"
              :rows="3"
              placeholder="请输入详细地址"
            />
          </el-form-item>

          <el-form-item label="设为默认">
            <el-switch v-model="addressForm.isDefault" />
          </el-form-item>

          <el-form-item>
            <el-button type="primary" @click="handleSubmit">保存</el-button>
            <el-button @click="$router.back()">取消</el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { createAddress, updateAddress, getAddressList } from '@/api/user'
import { ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const formRef = ref(null)

const addressId = ref(route.params.id)
const addressForm = reactive({
  contactName: '',
  phone: '',
  region: [],
  detail: '',
  isDefault: false
})

const rules = {
  contactName: [
    { required: true, message: '请输入联系人姓名', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  region: [
    { required: true, message: '请选择省市区', trigger: 'change' }
  ],
  detail: [
    { required: true, message: '请输入详细地址', trigger: 'blur' }
  ]
}

const regionOptions = [
  {
    value: 'guangdong',
    label: '广东省',
    children: [
      {
        value: 'shenzhen',
        label: '深圳市',
        children: [
          { value: 'nanshan', label: '南山区' },
          { value: 'futian', label: '福田区' }
        ]
      }
    ]
  }
]

const loadAddress = async () => {
  if (!addressId.value) return

  try {
    const res = await getAddressList()
    const address = res.data?.find(item => item.id === addressId.value)
    if (address) {
      addressForm.contactName = address.contactName
      addressForm.phone = address.phone
      addressForm.detail = address.detail
      addressForm.isDefault = !!address.isDefault
    }
  } catch (error) {
    console.error('加载地址失败:', error)
  }
}

const handleSubmit = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()

    const data = {
      contactName: addressForm.contactName,
      phone: addressForm.phone,
      province: addressForm.region[0],
      city: addressForm.region[1],
      district: addressForm.region[2],
      detail: addressForm.detail,
      isDefault: addressForm.isDefault ? 1 : 0
    }

    if (addressId.value) {
      await updateAddress(addressId.value, data)
      ElMessage.success('更新成功')
    } else {
      await createAddress(data)
      ElMessage.success('添加成功')
    }

    router.push('/addresses')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('保存失败:', error)
    }
  }
}

onMounted(() => {
  loadAddress()
})
</script>

<style lang="scss" scoped>
.address-edit {
  padding: 20px 0;

  .el-card {
    max-width: 600px;
    margin: 0 auto;
  }
}
</style>
