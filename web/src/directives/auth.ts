import type { Directive, DirectiveBinding } from 'vue'
import { useUserStore } from '@/store/modules/user'

// 自定义指令 v-auth：按钮级权限控制
// 用法：<el-button v-auth="'btn.Trademark.add'">添加品牌</el-button>
// 原理：从 pinia 读取 buttons，无权限时物理 el.remove() 移除该 DOM（不是 display:none，
//       避免 DevTools 改样式绕过展示控制）；真正的鉴权边界始终在后端。
// ⚠️ 删除按钮的 v-auth 挂在 el-popconfirm 外层：其 reference 插槽即根节点，
//    一并移除确认框与触发按钮，避免留下「没有扳机」的气泡确认框。
function applyAuth(el: HTMLElement, binding: DirectiveBinding<string>) {
  const userStore = useUserStore()
  // 保守策略：buttons 为空（未登录 / 信息未加载）或权限值为空时按「无权限」处理
  const buttons: string[] = userStore.buttons ?? []
  const required = binding.value
  if (!required || !buttons.includes(required)) {
    el.remove()
  }
}

const auth: Directive<HTMLElement, string> = {
  mounted: applyAuth,
  // 权限收紧（同一会话内 buttons 变化触发组件重渲染）时也同步移除，避免按钮残留；
  // 重复调用 el.remove() 是安全的（节点已无父节点时 no-op）。
  updated: applyAuth,
}

// 说明：项目路由守卫（router/index.ts 的 beforeEach）会先 await getUserInfo()
// 把 buttons 写入 store，再 return 放行渲染；因此组件 mounted 时 buttons 必然已就绪，
// 不会出现「信息未加载导致按钮被误删」的情况。上面的 ?? [] 仅作兜底防御。

export default auth
