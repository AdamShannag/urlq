import path from 'node:path'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  base: process.env.BASE_PATH ? `${process.env.BASE_PATH}/` : '/',
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { '@': path.resolve(import.meta.dirname, './src') },
  },
  optimizeDeps: { exclude: ['@electric-sql/pglite'] },
  server: {
    port: 5174,
    fs: { allow: [path.resolve(import.meta.dirname, '../../..')] },
    proxy: { '/api': process.env.URLQ_API ?? 'http://localhost:8080' },
  },
})
