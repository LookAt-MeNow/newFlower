<template>
  <div class="product-card" @click="goToDetail">
    <div class="product-image">
      <el-image :src="product.image" fit="cover" />
      <div class="product-actions">
        <el-button
          type="primary"
          circle
          @click.stop="addToCart"
        >
          <el-icon><ShoppingCart /></el-icon>
        </el-button>
      </div>
    </div>
    <div class="product-info">
      <h3 class="product-name">{{ product.name }}</h3>
      <p class="product-desc">{{ product.description }}</p>
      <div class="product-meta">
        <div class="product-price">
          <span class="current-price">¥{{ product.price }}</span>
          <span class="original-price" v-if="product.marketPrice">¥{{ product.marketPrice }}</span>
        </div>
        <div class="product-sales">已售 {{ product.sales }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useCartStore } from '@/store/cart'
import { ElMessage } from 'element-plus'

const props = defineProps({
  product: {
    type: Object,
    required: true
  }
})

const router = useRouter()
const cartStore = useCartStore()

const goToDetail = () => {
  router.push(`/product/${props.product.id}`)
}

const addToCart = async () => {
  const success = await cartStore.add(props.product, 1)
  if (success) {
    ElMessage.success('已加入购物车')
  } else {
    ElMessage.error('添加失败，请重试')
  }
}
</script>

<style lang="scss" scoped>
.product-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s;

  &:hover {
    transform: translateY(-5px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.1);
  }

  .product-image {
    position: relative;
    height: 200px;
    overflow: hidden;

    :deep(.el-image) {
      width: 100%;
      height: 100%;
    }

    .product-actions {
      position: absolute;
      bottom: 10px;
      right: 10px;
      opacity: 0;
      transition: opacity 0.3s;

      .el-button {
        background: #fff;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
      }
    }

    &:hover .product-actions {
      opacity: 1;
    }
  }

  .product-info {
    padding: 15px;

    .product-name {
      font-size: 16px;
      font-weight: 500;
      margin-bottom: 8px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .product-desc {
      font-size: 12px;
      color: #999;
      margin-bottom: 10px;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .product-meta {
      display: flex;
      justify-content: space-between;
      align-items: center;

      .product-price {
        .current-price {
          font-size: 20px;
          font-weight: bold;
          color: #f56c6c;
        }

        .original-price {
          font-size: 14px;
          color: #999;
          text-decoration: line-through;
          margin-left: 8px;
        }
      }

      .product-sales {
        font-size: 12px;
        color: #999;
      }
    }
  }
}
</style>
