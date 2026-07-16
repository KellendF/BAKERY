import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 开发期把 /api 代理到 Go 后端（默认 8080）。
// 生产环境请由 Nginx / Go 反向代理统一托管，或把 dist 放到 Go 静态目录下。
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
  build: {
    outDir: 'dist',
  },
})
