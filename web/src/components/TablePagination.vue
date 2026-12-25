<template>
  <el-pagination
    v-model:current-page="pageNo"
    v-model:page-size="pageSize"
    :total="total"
    :page-sizes="pageSizes"
    :layout="layout"
    @change="emit('change')"
  />
</template>

<script setup lang="ts">
// 通用分页栏：统一 pageNo/pageSize 的双向绑定与 @change 刷新约定，
// 避免各列表页重复写 el-pagination 且误绑 @current-change + @size-change 造成重复请求。
const pageNo = defineModel<number>('pageNo', { required: true })
const pageSize = defineModel<number>('pageSize', { required: true })

withDefaults(
  defineProps<{
    total: number
    pageSizes?: number[]
    layout?: string
  }>(),
  {
    pageSizes: () => [5, 10, 20],
    layout: 'total, sizes, prev, pager, next',
  },
)

const emit = defineEmits<{ change: [] }>()
</script>
