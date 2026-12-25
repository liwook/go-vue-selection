<template>
  <div class="home-wrapper">
    <el-card class="home-card" shadow="hover">
      <div class="greeting">
        <el-avatar :size="96" :src="avatarUrl" />
        <div class="text">
          <h2>{{ greeting }}，{{ userStore.name || '游客' }}</h2>
          <p>欢迎使用甄选后台管理系统</p>
        </div>
      </div>
    </el-card>
    <el-card class="welcome-card" shadow="hover" :body-style="{ padding: '0' }">
      <SvgIcon name="welcome" class="welcome-illustration" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { storeToRefs } from 'pinia'
import { computed } from 'vue'
import settings from '@/settings'
import { useUserStore } from '@/store/modules/user'
import { getGreeting } from '@/utils/greeting'

const userStore = useUserStore()
// 用 storeToRefs 保持响应式（头像走 computed 兜底，用户名直接读 userStore.name）
const { avatar } = storeToRefs(userStore)

const avatarUrl = computed(() => avatar.value || settings.defaultAvatar)
const greeting = computed(getGreeting)
</script>

<style scoped lang="scss">
.home-card {
  max-width: 100%;
  margin: 24px;
}
.welcome-card {
  max-width: 720px;
  margin: 16px auto 24px;
}
.greeting {
  display: flex;
  align-items: center;
  gap: 24px;
}
.text h2 {
  margin: 0 0 8px;
  font-size: 26px;
}
.text p {
  margin: 0;
  font-size: 16px;
  color: var(--el-text-color-secondary);
}
.welcome-illustration {
  display: block;
  width: 100% !important;
  max-width: 720px;
  height: auto !important;
  aspect-ratio: 1024 / 626;
  margin: 0 auto;
}
</style>
