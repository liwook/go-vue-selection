<template>
  <div ref="el" class="e-chart"></div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { EChartsOption } from '@/components/echarts'
import echarts from '@/components/echarts'

const props = defineProps<{
  option: EChartsOption
}>()

const el = ref<HTMLDivElement>()
let chart: echarts.ECharts | null = null
let observer: ResizeObserver | null = null

onMounted(() => {
  if (!el.value) return
  chart = echarts.init(el.value)
  chart.setOption(props.option, true)

  // 用 ResizeObserver 观察图表容器自身尺寸变化（列宽因 flex 重排时也能即时自适应）
  observer = new ResizeObserver(() => {
    chart?.resize()
  })
  observer.observe(el.value)
})

// option 变化（含响应式数据更新）时重绘
watch(
  () => props.option,
  (opt) => {
    // notMerge：option 结构变化时清除旧 series，避免残留旧图表
    chart?.setOption(opt, true)
  },
  { deep: true },
)

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
  chart?.dispose()
  chart = null
})
</script>

<style scoped>
.e-chart {
  width: 100%;
  height: 100%;
}
</style>
