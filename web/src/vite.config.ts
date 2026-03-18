/**
 * Vite configuration for the web frontend
 * @file vite.config.ts
 * @description Handles external dependencies (like 'aos') to prevent build failures
 */
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src')
    }
  },
  build: {
    rollupOptions: {
      // Externalize dependencies that should not be bundled
      external: ['aos'],
      // Optional: Provide manual resolver if needed
      // alias: {
      //   aos: path.resolve('node_modules', 'aos')
      // }
    }
  },
  // Optional: Pre-bundle dependencies for better performance
  optimizeDeps: {
    include: ['aos']
  }
})