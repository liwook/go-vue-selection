<template>
  <div class="layout-tabbar-setting">
    <!-- 全屏：原生 Fullscreen API，不引入 screenfull -->
    <el-tooltip content="全屏" placement="bottom">
      <el-icon class="layout-setting-icon" @click="toggleFullscreen">
        <FullScreen />
      </el-icon>
    </el-tooltip>

    <!-- 暗黑模式：切 html.dark 类，状态由 utils/theme 共享给侧栏菜单 -->
    <el-tooltip :content="isDark ? '亮色模式' : '暗黑模式'" placement="bottom">
      <el-icon class="layout-setting-icon" @click="setDark(!isDark)">
        <component :is="isDark ? Sunny : Moon" />
      </el-icon>
    </el-tooltip>

    <!-- 主题色：选色后写入 --el-color-primary 变体 -->
    <el-color-picker
      :model-value="primaryColor"
      :predefine="predefineColors"
      @change="changePrimary"
    />
  </div>
</template>

<script setup lang="ts">
import { FullScreen, Moon, Sunny } from '@element-plus/icons-vue'
import { ref } from 'vue'
import { getStoredPrimaryColor, isDark, setDark, setPrimaryColor } from '@/utils/theme'

// 初始化为持久化主题色，避免刷新后选择器显示与页面实际不一致
const primaryColor = ref(getStoredPrimaryColor())

// 主题色预设（点开选择器时快速选）
const predefineColors = ['#409EFF', '#1677ff', '#7265e6', '#28c76f', '#f5222d', '#fa541c']

const toggleFullscreen = () => {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

const changePrimary = (color: string | null) => {
  if (!color) return
  primaryColor.value = color
  setPrimaryColor(color)
}
</script>

<style scoped lang="scss">
.layout-tabbar-setting {
  display: flex;
  align-items: center;
  gap: 18px;
}
.layout-setting-icon {
  font-size: 20px;
  cursor: pointer;
  color: #606266;
  transition: color 0.2s;
  &:hover {
    color: var(--el-color-primary);
  }
}
</style>
