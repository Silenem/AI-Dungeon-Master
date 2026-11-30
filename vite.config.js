import react from '@vitejs/plugin-react'
import { fileURLToPath } from 'node:url'
import { env } from 'node:process'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: { '/api': env.AIDM_API_PROXY_TARGET || 'http://127.0.0.1:8080' },
  },
  build: {
    rolldownOptions: {
      input: {
        profile: fileURLToPath(new URL('./index.html', import.meta.url)),
        auth: fileURLToPath(new URL('./auth/index.html', import.meta.url)),
      },
    },
  },
})
