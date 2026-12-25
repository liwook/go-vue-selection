import { fileURLToPath } from 'node:url'
import vue from '@vitejs/plugin-vue'
import UnpluginSvgComponent from 'unplugin-svg-component/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import Components from 'unplugin-vue-components/vite'
import { defineConfig, lazyPlugins, loadEnv } from 'vite-plus'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')

  return {
    fmt: {
      semi: false,
      singleQuote: true,
      printWidth: 100,
      tabWidth: 2,
      useTabs: false,
      trailingComma: 'all',
      endOfLine: 'lf',
      sortImports: false,
      sortPackageJson: false,
      ignorePatterns: [
        '**/dist/**',
        '**/node_modules/**',
        '**/*.md',
        '**/*.yml',
        '**/*.yaml',
        '**/*.toml',
        '**/*.toml.example',
        '**/*.jsonc',
        'src/api/schema.d.ts',
        'src/svg-component*.d.ts',
      ],
    },
    lint: {
      ignorePatterns: [
        '**/dist/**',
        '**/node_modules/**',
        'src/api/schema.d.ts',
        'src/svg-component*.d.ts',
      ],
      jsPlugins: [{ name: 'vite-plus', specifier: 'vite-plus/oxlint-plugin' }],
      rules: {
        'vite-plus/prefer-vite-plus-imports': 'error',
      },
      options: {
        typeAware: true,
        typeCheck: true,
      },
    },
    plugins: lazyPlugins(() => [
      vue(),
      Components({
        resolvers: [ElementPlusResolver({ importStyle: 'sass' })],
      }),
      UnpluginSvgComponent({
        iconDir: 'src/icons', // 本地 svg 目录
        prefix: '', // 组件前缀，空=直接用文件名
        componentName: 'SvgIcon',
        treeShaking: true,
        dts: true,
        dtsDir: 'src',
        preserveColor: /(welcome|logo)/, // 保留彩色 svg 的原色（不替换为 currentColor）
      }),
    ]),

    css: {
      preprocessorOptions: {
        scss: {
          additionalData: `
          @use "@/styles/element/index.scss" as *;
          @use "@/styles/variables.scss" as *;
        `,
        },
      },
    },
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },

    build: {
      // 拆 vendor chunk：把体积大且基本不变的 echarts 单独成包，
      // 浏览器可并行下载 + 长期缓存命中后秒开，避免全量塞进 screen chunk 拖慢首屏。
      rollupOptions: {
        output: {
          manualChunks(id) {
            if (id.includes('node_modules/echarts') || id.includes('node_modules/zrender')) {
              return 'echarts'
            }
            if (id.includes('node_modules')) {
              return 'vendor'
            }
          },
        },
      },
    },

    // 仅 pnpm run dev 时生效，pnpm run build:prod 打包时此配置被忽略。
    // 后端接口前缀为 /api/v1/，前端 baseURL 用 /api + 请求路径 /v1/... 拼成 /api/v1/...，
    // 因此代理【不】重写（剥离）/api 前缀，直接原样转发，避免把 /api 误删导致 404。
    // 生产环境 Nginx 需用 proxy_pass http://backend（末尾不带 /）以保持同样行为。
    server: {
      proxy: {
        '/api': {
          // 复用 .env 里的地址；缺少 .env.development 时兜底本地后端，避免 undefined 导致代理报错
          target: env.API_PROXY_TARGET || 'http://localhost:9000',
          changeOrigin: true,
          // 不 rewrite：保留 /api 前缀，转发到后端即 /api/v1/...
        },
      },
    },
  }
})
