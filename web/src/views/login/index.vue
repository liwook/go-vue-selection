<template>
  <div class="login">
    <el-form ref="loginForms" :model="loginForm" :rules="rules" class="login-form">
      <h1 class="title">登录</h1>
      <el-form-item prop="username">
        <el-input
          v-model="loginForm.username"
          :prefix-icon="User"
          type="text"
          placeholder="用户名"
        />
      </el-form-item>
      <el-form-item prop="password">
        <el-input
          v-model="loginForm.password"
          :prefix-icon="Lock"
          type="password"
          placeholder="密码"
          show-password
          @keyup.enter="login"
        />
      </el-form-item>
      <el-form-item>
        <el-button
          :loading="loading"
          class="login-btn"
          type="primary"
          size="default"
          @click="login"
        >
          登录
        </el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { Lock, User } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElNotification } from 'element-plus'
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/store/modules/user'

const useStore = useUserStore()
const $router = useRouter()
const $route = useRoute()

const loading = ref(false)
const loginForms = ref<FormInstance>()

// 不预填演示账号密码，避免生产环境泄露默认凭据
const loginForm = ref({
  username: '',
  password: '',
})

const rules = ref<FormRules<typeof loginForm.value>>({
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '长度 3~20 个字符', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '长度 6~20 个字符', trigger: 'blur' },
  ],
})

async function login() {
  // 表单校验
  const formEl = loginForms.value
  if (!formEl) return
  const valid = await formEl.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    // 调用 store 的 userLogin（内部调 client.POST，失败会 throw）
    await useStore.userLogin({
      username: loginForm.value.username,
      password: loginForm.value.password,
    })
    // 登录成功：只接受站内绝对路径，避免 query.redirect 造成开放重定向
    const raw = $route.query.redirect
    const redirect =
      typeof raw === 'string' &&
      raw.startsWith('/') &&
      !raw.startsWith('//') &&
      !raw.startsWith('/login')
        ? raw
        : '/home'
    await $router.push(redirect)
    ElNotification({ type: 'success', message: '登录成功' })
  } catch {
    /* 登录失败：client 中间件已弹错误提示，不再重复提示 */
  } finally {
    loading.value = false
  }
}
</script>

<style scoped lang="scss">
.login {
  width: 100%;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1f4037 0%, #99f2c8 100%);

  .login-form {
    width: 360px;
    padding: 30px;
    border-radius: 12px;
    background: rgba(255, 255, 255, 0.9);

    .title {
      text-align: center;
      margin-bottom: 20px;
      color: #333;
    }

    .login-btn {
      width: 100%;
    }
  }
}
</style>
