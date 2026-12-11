import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// The dev-server port is chosen by scripts/dev.mjs (starting at 5180, the
// minimum allowed frontend port). The proxy forwards API calls to the Go
// backend during web-mode development; in production the Go server serves the
// built assets itself and no proxy is involved.
const backendPort = process.env.HTTP_SENDER_BACKEND_PORT || '8190'

export default defineConfig({
  plugins: [vue()],
  server: {
    host: '127.0.0.1',
    port: 5180,
    strictPort: true,
    proxy: {
      '/api': {
        target: `http://127.0.0.1:${backendPort}`,
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
})
