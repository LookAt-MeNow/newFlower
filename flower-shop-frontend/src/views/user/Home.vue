<template>
  <div class="home">
    <!-- 轮播图 -->
    <el-carousel :interval="4000" type="card" height="400px" class="banner">
      <el-carousel-item v-for="item in banners" :key="item.id">
        <div class="banner-item">
          <el-image :src="item.image" fit="cover" />
          <div class="banner-text">
            <h3>{{ item.title }}</h3>
            <p>{{ item.description }}</p>
          </div>
        </div>
      </el-carousel-item>
    </el-carousel>

    <!-- 分类导航 -->
    <div class="section category-section">
      <div class="container">
        <h2 class="section-title">花卉分类</h2>
        <div class="category-grid">
          <div
            v-for="category in categories"
            :key="category.id"
            class="category-item"
            @click="goToProducts(category.id)"
          >
            <div class="category-icon">
              <el-icon><Flower /></el-icon>
            </div>
            <span>{{ category.name }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 热销商品 -->
    <div class="section hot-section">
      <div class="container">
        <div class="section-header">
          <h2 class="section-title">热销推荐</h2>
          <el-link type="primary" @click="$router.push('/products')">查看更多 <el-icon><ArrowRight /></el-icon></el-link>
        </div>
        <el-row :gutter="20">
          <el-col :xs="24" :sm="12" :md="8" :lg="6" v-for="product in hotProducts" :key="product.id">
            <ProductCard :product="product" />
          </el-col>
        </el-row>
      </div>
    </div>

    <!-- 新品上市 -->
    <div class="section new-section">
      <div class="container">
        <div class="section-header">
          <h2 class="section-title">新品上市</h2>
          <el-link type="primary" @click="$router.push('/products')">查看更多 <el-icon><ArrowRight /></el-icon></el-link>
        </div>
        <el-row :gutter="20">
          <el-col :xs="24" :sm="12" :md="8" :lg="6" v-for="product in newProducts" :key="product.id">
            <ProductCard :product="product" />
          </el-col>
        </el-row>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getCategories, getHotProducts } from '@/api/product'
import ProductCard from '@/components/ProductCard.vue'

const router = useRouter()
const categories = ref([])
const hotProducts = ref([])
const newProducts = ref([])
const banners = ref([
  { id: 1, title: '情人节特惠', description: '精选玫瑰，表达你的爱意', image: 'https://picsum.photos/1200/400?random=1' },
  { id: 2, title: '母亲节专题', description: '康乃馨，献给最爱的妈妈', image: 'https://picsum.photos/1200/400?random=2' },
  { id: 3, title: '开业庆典', description: '喜庆花篮，祝福生意兴隆', image: 'https://picsum.photos/1200/400?random=3' }
])

const goToProducts = (categoryId) => {
  router.push({ path: '/products', query: { categoryId } })
}

const fetchData = async () => {
  try {
    const [catRes, hotRes] = await Promise.all([
      getCategories(),
      getHotProducts({ limit: 8 })
    ])
    categories.value = catRes.data || []
    hotProducts.value = hotRes.data?.list || []
    newProducts.value = hotRes.data?.list?.slice(0, 4) || []
  } catch (error) {
    console.error('获取数据失败:', error)
  }
}

onMounted(() => {
  fetchData()
})
</script>

<style lang="scss" scoped>
.home {
  .banner {
    margin-bottom: 30px;

    .banner-item {
      position: relative;
      height: 100%;

      :deep(.el-image) {
        width: 100%;
        height: 100%;
      }

      .banner-text {
        position: absolute;
        bottom: 40px;
        left: 60px;
        color: #fff;
        text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.5);

        h3 {
          font-size: 32px;
          margin-bottom: 10px;
        }

        p {
          font-size: 18px;
        }
      }
    }
  }

  .section {
    margin-bottom: 40px;
    padding: 30px 0;

    &-title {
      font-size: 24px;
      text-align: center;
      margin-bottom: 30px;
      position: relative;

      &::after {
        content: '';
        position: absolute;
        bottom: -10px;
        left: 50%;
        transform: translateX(-50%);
        width: 60px;
        height: 3px;
        background: #67c23a;
      }
    }

    &-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 20px;
    }
  }

  .category-section {
    background: #fff;

    .category-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
      gap: 20px;

      .category-item {
        display: flex;
        flex-direction: column;
        align-items: center;
        padding: 20px;
        cursor: pointer;
        transition: all 0.3s;

        &:hover {
          transform: translateY(-5px);
          box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
        }

        .category-icon {
          width: 60px;
          height: 60px;
          background: #f0f9eb;
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          margin-bottom: 10px;

          .el-icon {
            font-size: 30px;
            color: #67c23a;
          }
        }

        span {
          font-size: 14px;
          color: #666;
        }
      }
    }
  }

  .hot-section,
  .new-section {
    background: #f5f5f5;
  }
}
</style>
