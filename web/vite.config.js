import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
    plugins: [vue()],
    resolve: {
        alias: {
            '@': fileURLToPath(new URL('./src', import.meta.url))
        }
    },
    build: {
        outDir: '../internal/webui/dist',
        emptyOutDir: true,
        rolldownOptions: {
            output: {
                codeSplitting: {
                    groups: [
                        {
                            name: 'naive-ui',
                            test: /node_modules[\\/]naive-ui/,
                            // minSize: 300000,  // не дробить на файлы меньше ~300 КБ (до сжатия)
                            //maxSize: 1200000, // резать только если кусок превысил ~1.2 МБ (это даст ~350–400 КБ после сжатия)
                            priority: 20,
                        },
                        {
                            name: 'vendor',
                            test: /node_modules/,
                            priority: 10,
                        },
                    ],
                },
            },
        }
    },
    server: {
        port: 5173,
        proxy: {
            '/api': {
                target: 'http://localhost:8128',
                changeOrigin: true
            }
        }
    }
})
