<template>
  <div class="product-edit">
    <div class="container">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>{{ isEdit ? '编辑商品' : '新增商品' }}</span>
            <el-button @click="$router.back()">返回</el-button>
          </div>
        </template>

        <el-form
          ref="formRef"
          :model="productForm"
          :rules="rules"
          label-width="120px"
        >
          <el-form-item label="商品名称" prop="name">
            <el-input v-model="productForm.name" placeholder="请输入商品名称" />
          </el-form-item>

          <el-form-item label="商品编号" prop="sn">
            <el-input v-model="productForm.sn" placeholder="请输入商品编号" />
          </el-form-item>

          <el-form-item label="所属分类" prop="categoryId">
            <el-select v-model="productForm.categoryId" placeholder="请选择分类" style="width: 100%">
              <el-option
                v-for="category in categories"
                :key="category.id"
                :label="category.name"
                :value="category.id"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="商品价格" prop="price">
            <el-input-number v-model="productForm.price" :min="0" :precision="2" :step="0.01" style="width: 100%" />
          </el-form-item>

          <el-form-item label="市场价" prop="marketPrice">
            <el-input-number v-model="productForm.marketPrice" :min="0" :precision="2" :step="0.01" style="width: 100%" />
          </el-form-item>

          <el-form-item label="库存数量" prop="stock">
            <el-input-number v-model="productForm.stock" :min="0" style="width: 100%" />
          </el-form-item>

          <el-form-item label="计量单位" prop="unit">
            <el-input v-model="productForm.unit" placeholder="如：束、盆、朵" />
          </el-form-item>

          <el-form-item label="商品图片" prop="image">
            <el-input v-model="productForm.image" placeholder="请输入图片 URL" />
            <el-image
              v-if="productForm.image"
              :src="productForm.image"
              fit="cover"
              style="width: 100px; height: 100px; margin-top: 10px"
            />
          </el-form-item>

          <el-form-item label="商品描述" prop="description">
            <el-input
              v-model="productForm.description"
              type="textarea"
              :rows="3"
              placeholder="请输入商品描述"
            />
          </el-form-item>

          <el-form-item label="商品详情" prop="detail">
            <el-input
              v-model="productForm.detail"
              type="textarea"
              :rows="5"
              placeholder="请输入商品详情（支持 HTML）"
            />
          </el-form-item>

          <el-form-item label="排序" prop="sort">
            <el-input-number v-model="productForm.sort" :min="0" style="width: 100%" />
          </el-form-item>

          <el-form-item>
            <el-button type="primary" @click="handleSubmit" :loading="loading">保存</el-button>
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
import { createProduct, updateProduct, getProductDetail, getCategories } from '@/api/product'
import { ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const formRef = ref(null)
const loading = ref(false)

const productId = ref(route.params.id)
const isEdit = !!productId.value
const categories = ref([])

const productForm = reactive({
  name: '',
  sn: '',
  categoryId: null,
  price: 0,
  marketPrice: 0,
  stock: 0,
  unit: '束',
  image: '',
  description: '',
  detail: '',
  sort: 0
})

const rules = {
  name: [{ required: true, message: '请输入商品名称', trigger: 'blur' }],
  sn: [{ required: true, message: '请输入商品编号', trigger: 'blur' }],
  categoryId: [{ required: true, message: '请选择分类', trigger: 'change' }],
  price: [{ required: true, message: '请输入商品价格', trigger: 'blur' }],
  stock: [{ required: true, message: '请输入库存数量', trigger: 'blur' }],
  unit: [{ required: true, message: '请输入计量单位', trigger: 'blur' }]
}

const fetchCategories = async () => {
  try {
    const res = await getCategories()
    categories.value = res.data || []
  } catch (error) {
    console.error('获取分类失败:', error)
  }
}

const loadProduct = async () => {
  if (!productId.value) return

  loading.value = true
  try {
    const res = await getProductDetail(productId.value)
    const data = res.data
    productForm.name = data.name
    productForm.sn = data.sn
    productForm.categoryId = data.categoryId
    productForm.price = data.price
    productForm.marketPrice = data.marketPrice
    productForm.stock = data.stock
    productForm.unit = data.unit
    productForm.image = data.image
    productForm.description = data.description
    productForm.detail = data.detail
    productForm.sort = data.sort
  } catch (error) {
    console.error('加载商品失败:', error)
    ElMessage.error('商品不存在')
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  if (!formRef.value) return

  loading.value = true
  try {
    await formRef.value.validate()

    if (isEdit) {
      await updateProduct(productId.value, productForm)
      ElMessage.success('更新成功')
    } else {
      await createProduct(productForm)
      ElMessage.success('创建成功')
    }

    router.push('/admin/products')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('保存失败:', error)
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchCategories()
  if (isEdit) {
    loadProduct()
  }
})
</script>

<style lang="scss" scoped>
.product-edit {
  padding: 20px 0;

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}
</style>
