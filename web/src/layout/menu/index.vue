<template>
  <!-- 根层用 el-menu 容器；递归子层只渲染菜单项，不重复套 el-menu -->
  <el-menu
    v-if="isRoot"
    :default-active="$route.path"
    :background-color="isDark ? '#141414' : '#001529'"
    :text-color="isDark ? '#e5eaf3' : '#fff'"
  >
    <SideMenu :menu-list="menuList" :parent-path="parentPath" :is-root="false" />
  </el-menu>

  <template v-else>
    <template v-for="item in menuList" :key="item.path">
      <!-- 叶子节点（可见 children 为 0 或 1）：直接渲染菜单项 -->
      <el-menu-item
        v-if="isLeaf(item) && !leaf(item).meta?.hidden"
        :index="resolvePath(leaf(item).path)"
        @click="goRoute(resolvePath(leaf(item).path))"
      >
        <el-icon><component :is="getIcon(leaf(item).meta?.icon)" /></el-icon>
        <span>{{ leaf(item).meta?.title }}</span>
      </el-menu-item>

      <!-- 多个可见子节点：渲染可展开子菜单 -->
      <el-sub-menu
        v-else-if="visibleChildren(item).length > 1 && item.meta?.title"
        :index="resolvePath(item.path)"
      >
        <template #title>
          <el-icon><component :is="getIcon(item.meta?.icon)" /></el-icon>
          <span>{{ item.meta?.title }}</span>
        </template>
        <SideMenu
          :menu-list="visibleChildren(item)"
          :parent-path="resolvePath(item.path)"
          :is-root="false"
        />
      </el-sub-menu>
    </template>
  </template>
</template>

<script setup lang="ts">
import type { RouteRecordRaw } from 'vue-router'
import { useRouter } from 'vue-router'
import { getRouteIcon } from '@/utils/icons'
import { isDark } from '@/utils/theme'

// 给递归组件起名字，才能在自己模板里用 <SideMenu> 调用自己
defineOptions({ name: 'SideMenu' })

// 根层默认 true：layout 调用 <Menu :menu-list="..."/> 不传 isRoot 时，自动套 el-menu 容器
const props = withDefaults(
  defineProps<{
    menuList: RouteRecordRaw[]
    parentPath?: string
    isRoot?: boolean
  }>(),
  { isRoot: true, parentPath: '' },
)

const $router = useRouter()

// 先过滤 hidden 子项（如 '/' 下的 profile），否则容器路由会被误判为多子节点而整块跳过
const visibleChildren = (item: RouteRecordRaw) =>
  (item.children ?? []).filter((child) => !child.meta?.hidden)

// 叶子判断：可见子节点为 0 或 1（单个子节点会“折叠”成菜单项展示）
const isLeaf = (item: RouteRecordRaw) => visibleChildren(item).length <= 1

// 取出真正要展示的那个节点：单可见子节点时返回它，否则返回自身
const leaf = (item: RouteRecordRaw) => {
  const children = visibleChildren(item)
  return children.length === 1 ? children[0] : item
}

// 拼完整路径：绝对路径直接用，相对路径拼上父级路径
const resolvePath = (path: string) =>
  path.startsWith('/') ? path : props.parentPath ? `${props.parentPath}/${path}` : `/${path}`

// 图标统一从 utils/icons 取，避免多处维护
const getIcon = getRouteIcon

// 点击菜单项跳转
const goRoute = (path: string) => $router.push(path)
</script>
