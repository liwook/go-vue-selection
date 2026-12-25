<template>
  <div class="category-cascader">
    <el-select
      v-model="c1"
      placeholder="一级分类"
      clearable
      :disabled="disabled"
      @change="onC1Change"
    >
      <el-option v-for="c in c1List" :key="c.category1Id" :label="c.name" :value="c.category1Id" />
    </el-select>
    <el-select
      v-model="c2"
      placeholder="二级分类"
      clearable
      :disabled="disabled || !c1"
      @change="onC2Change"
    >
      <el-option v-for="c in c2List" :key="c.category2Id" :label="c.name" :value="c.category2Id" />
    </el-select>
    <el-select
      v-model="c3"
      placeholder="三级分类"
      clearable
      :disabled="disabled || !c2"
      @change="onC3Change"
    >
      <el-option v-for="c in c3List" :key="c.category3Id" :label="c.name" :value="c.category3Id" />
    </el-select>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { client } from '@/api/client'
import type { components } from '@/api/schema'

type Category1 = components['schemas']['types.Category1']
type Category2 = components['schemas']['types.Category2']
type Category3 = components['schemas']['types.Category3']

const props = defineProps<{ disabled?: boolean }>()
const c1 = defineModel<string>('c1')
const c2 = defineModel<string>('c2')
const c3 = defineModel<string>('c3')

const c1List = ref<Category1[]>([])
const c2List = ref<Category2[]>([])
const c3List = ref<Category3[]>([])

async function loadC1() {
  c1List.value = (await client.GET('/api/v1/product/category1')).data?.data ?? []
}
// 请求序号：快速切换上级分类时丢弃过期响应，避免旧结果覆盖新列表
let c2Seq = 0
let c3Seq = 0

async function loadC2(category1Id: string) {
  const seq = ++c2Seq
  const data =
    (
      await client.GET('/api/v1/product/category2/{category1Id}', {
        params: { path: { category1Id } },
      })
    ).data?.data ?? []
  if (seq === c2Seq) c2List.value = data
}
async function loadC3(category2Id: string) {
  const seq = ++c3Seq
  const data =
    (
      await client.GET('/api/v1/product/category3/{category2Id}', {
        params: { path: { category2Id } },
      })
    ).data?.data ?? []
  if (seq === c3Seq) c3List.value = data
}

// 仅清空下级状态，加载统一交给 watch(c1)/watch(c2)，避免 @change 与 watch 重复发请求
function onC1Change() {
  c2Seq++
  c3Seq++
  c2.value = ''
  c3.value = ''
  c2List.value = []
  c3List.value = []
}
function onC2Change() {
  c3Seq++
  c3.value = ''
  c3List.value = []
}
function onC3Change() {
  /* c3 变化由 v-model 同步给父组件 */
}

onMounted(loadC1)

// 统一由 model 变化驱动逐级加载（含外部回填场景），每个层级只发一次请求
watch(c1, (val) => {
  if (val) void loadC2(val)
})
watch(c2, (val) => {
  if (val) void loadC3(val)
})

// 暴露给父组件在新增完成后重置
defineExpose({
  reset: () => {
    c1.value = ''
    c2.value = ''
    c3.value = ''
    c2List.value = []
    c3List.value = []
  },
})
void props
</script>

<style scoped>
.category-cascader {
  display: flex;
  gap: 8px;
}
.category-cascader .el-select {
  min-width: 140px;
}
</style>
