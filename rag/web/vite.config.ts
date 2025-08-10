import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/ingest': 'http://localhost:8081',
      '/query': 'http://localhost:8081',
      '/health': 'http://localhost:8081',
      '/metrics': 'http://localhost:8081',
    }
  }
})
