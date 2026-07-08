<template>
  <div class="products">
    <div class="container">
      <!-- 搜索和筛选 -->
      <div class="filter-section">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索商品"
          clearable
          @clear="handleSearch"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button @click="handleSearch">搜索</el-button>
          </template>
        </el-input>

        <el-select v-model="filterParams.categoryId" placeholder="全部分类" clearable @change="handleFilter">
          <el-option
            v-for="category in categories"
            :key="category.id"
            :label="category.name"
            :value="category.id"
          />
        </el-select>
      </div>

      <!-- 商品列表 -->
      <el-row :gutter="20">
        <el-col
          v-for="product in productList"
          :key="product.id"
          :xs="24"
          :sm="12"
          :md="8"
          :lg="6"
        >
          <ProductCard :product="product" />
        </el-col>
      </el-row>

      <!-- 分页 -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[12, 24, 36, 48]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
        class="pagination"
      />

      <!-- 空状态 -->
      <el-empty v-if="!loading && productList.length === 0" description="暂无商品" />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { getProductList, getCategories } from '@/api/product'
import ProductCard from '@/components/ProductCard.vue'

const route = useRoute()
const loading = ref(false)
const categories = ref([])
const productList = ref([])
const searchKeyword = ref('')
const filterParams = reactive({
  categoryId: null
})
const pagination = reactive({
  page: 1,
  pageSize: 12,
  total: 0
})

const fetchCategories = async () => {
  try {
    const res = await getCategories()
    categories.value = res.data || []
  } catch (error) {
    console.error('获取分类失败:', error)
  }
}

const fetchProducts = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      pageSize: pagination.pageSize,
      ...filterParams
    }
    if (searchKeyword.value) {
      params.keyword = searchKeyword.value
    }
    const res = await getProductList(params)
    productList.value = res.data?.list || []
    pagination.total = res.data?.total || 0
  } catch (error) {
    console.error('获取商品列表失败:', error)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.page = 1
  fetchProducts()
}

const handleFilter = () => {
  pagination.page = 1
  fetchProducts()
}

const handlePageChange = (page) => {
  pagination.page = page
  fetchProducts()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  fetchProducts()
}

watch(() => route.query.categoryId, (categoryId) => {
  filterParams.categoryId = categoryId ? Number(categoryId) : null
  fetchProducts()
})

onMounted(() => {
  fetchCategories()
  if (route.query.categoryId) {
    filterParams.categoryId = Number(route.query.categoryId)
  }
  fetchProducts()
})
</script>

<style lang="scss" scoped>
.products {
  padding: 20px 0;

  .filter-section {
    display: flex;
    gap: 20px;
    margin-bottom: 30px;

    .el-input,
    .el-select {
      flex: 1;
      max-width: 300px;
    }
  }

  .pagination {
    margin-top: 30px;
    display: flex;
    justify-content: center;
  }
}
</style>
