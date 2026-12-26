import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    proxy: { '/v1': { target: 'http://localhost:18090', changeOrigin: true }, '/uploads': { target: 'http://localhost:18090', changeOrigin: true } },
  },
})
