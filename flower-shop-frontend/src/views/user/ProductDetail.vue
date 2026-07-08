<template>
  <div class="product-detail">
    <div class="container">
      <el-breadcrumb separator="/">
        <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
        <el-breadcrumb-item :to="{ path: '/products' }">商品列表</el-breadcrumb-item>
        <el-breadcrumb-item>{{ product.name }}</el-breadcrumb-item>
      </el-breadcrumb>

      <div v-if="loading" class="loading">
        <el-spinner />
      </div>

      <div v-else-if="product" class="detail-content">
        <el-row :gutter="40">
          <el-col :span="10">
            <div class="product-image">
              <el-image :src="product.image" fit="cover" class="main-image" />
            </div>
          </el-col>
          <el-col :span="14">
            <div class="product-info">
              <h1 class="product-name">{{ product.name }}</h1>
              <p class="product-sn">商品编号：{{ product.sn }}</p>
              
              <div class="product-price">
                <span class="current-price">¥{{ product.price }}</span>
                <span class="original-price" v-if="product.marketPrice">¥{{ product.marketPrice }}</span>
                <span class="discount" v-if="product.marketPrice">
                  {{ Math.round((product.price / product.marketPrice) * 10) }}折
                </span>
              </div>

              <div class="product-stock">
                <el-tag :type="product.stock > 0 ? 'success' : 'danger'">
                  {{ product.stock > 0 ? `库存：${product.stock}${product.unit}` : '已售罄' }}
                </el-tag>
              </div>

              <div class="product-sales">
                <span>累计销量：{{ product.sales }}{{ product.unit }}</span>
              </div>

              <div class="product-desc">
                <h4>商品描述</h4>
                <p>{{ product.description }}</p>
              </div>

              <div class="product-actions">
                <el-input-number
                  v-model="quantity"
                  :min="1"
                  :max="product.stock"
                  @change="handleQuantityChange"
                />
                <el-button
                  type="primary"
                  size="large"
                  @click="addToCart"
                  :disabled="product.stock === 0"
                >
                  <el-icon><ShoppingCart /></el-icon>
                  加入购物车
                </el-button>
                <el-button
                  size="large"
                  @click="buyNow"
                  :disabled="product.stock === 0"
                >
                  立即购买
                </el-button>
              </div>
            </div>
          </el-col>
        </el-row>

        <!-- 商品详情 -->
        <div class="product-detail-content mt-20">
          <el-tabs v-model="activeTab">
            <el-tab-pane label="商品详情" name="detail">
              <div v-html="product.detail" class="detail-html" />
            </el-tab-pane>
            <el-tab-pane label="购买须知" name="notice">
              <ul>
                <li>1. 鲜花为生鲜产品，签收后请及时验收</li>
                <li>2. 因运输原因可能出现少量损耗，请及时联系客服</li>
                <li>3. 鲜花颜色可能因季节略有差异，请以实物为准</li>
                <li>4. 配送范围：全市范围内免费配送</li>
              </ul>
            </el-tab-pane>
          </el-tabs>
        </div>
      </div>

      <el-empty v-else description="商品不存在" />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getProductDetail, addToCart as apiAddToCart } from '@/api/product'
import { useCartStore } from '@/store/cart'
import { ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const cartStore = useCartStore()

const loading = ref(true)
const activeTab = ref('detail')
const quantity = ref(1)
const product = ref(null)

const fetchProductDetail = async () => {
  loading.value = true
  try {
    const res = await getProductDetail(route.params.id)
    product.value = res.data
  } catch (error) {
    console.error('获取商品详情失败:', error)
    ElMessage.error('商品不存在')
  } finally {
    loading.value = false
  }
}

const handleQuantityChange = (val) => {
  quantity.value = val
}

const addToCart = async () => {
  try {
    await apiAddToCart({ productId: product.value.id, quantity: quantity.value })
    await cartStore.fetchCart()
    ElMessage.success('已加入购物车')
  } catch (error) {
    ElMessage.error('添加失败，请先登录')
    router.push('/login')
  }
}

const buyNow = () => {
  router.push({
    path: '/cart',
    query: { buyNow: 'true', productId: product.value.id, quantity: quantity.value }
  })
}

onMounted(() => {
  fetchProductDetail()
})
</script>

<style lang="scss" scoped>
.product-detail {
  padding: 20px 0;

  .loading {
    display: flex;
    justify-content: center;
    padding: 50px;
  }

  .detail-content {
    margin-top: 20px;

    .product-image {
      .main-image {
        width: 100%;
        height: 400px;
        border-radius: 8px;
      }
    }

    .product-info {
      .product-name {
        font-size: 24px;
        margin-bottom: 10px;
      }

      .product-sn {
        color: #999;
        font-size: 14px;
        margin-bottom: 20px;
      }

      .product-price {
        margin-bottom: 20px;

        .current-price {
          font-size: 32px;
          font-weight: bold;
          color: #f56c6c;
        }

        .original-price {
          font-size: 18px;
          color: #999;
          text-decoration: line-through;
          margin-left: 10px;
        }

        .discount {
          font-size: 14px;
          color: #f56c6c;
          margin-left: 10px;
        }
      }

      .product-stock,
      .product-sales {
        margin-bottom: 15px;
        font-size: 14px;
      }

      .product-desc {
        margin-bottom: 20px;

        h4 {
          font-size: 16px;
          margin-bottom: 10px;
        }

        p {
          color: #666;
          line-height: 1.6;
        }
      }

      .product-actions {
        display: flex;
        gap: 15px;
        align-items: center;

        .el-input-number {
          width: 120px;
        }

        .el-button {
          min-width: 120px;
        }
      }
    }

    .product-detail-content {
      background: #fff;
      padding: 30px;
      border-radius: 8px;

      .detail-html {
        line-height: 1.8;

        img {
          max-width: 100%;
        }
      }

      ul {
        li {
          margin: 10px 0;
          padding-left: 20px;
          position: relative;

          &::before {
            content: '•';
            position: absolute;
            left: 0;
            color: #67c23a;
          }
        }
      }
    }
  }
}
</style>
