import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
    plugins: [react()],
    resolve: {
        alias: {
            '@': path.resolve(__dirname, './src'),
        },
    },
    server: {
        port: 3000,
        host: true,
        proxy: {
            '/api/v1/alerts': {
                target: process.env.ALERT_SERVICE_URL || 'http://localhost:8082',
                changeOrigin: true,
            },
            '/api': {
                target: process.env.PROXY_TARGET || 'http://localhost:8081',
                changeOrigin: true,
            },
        },
    },
    preview: {
        port: 3000,
        host: true,
        proxy: {
            '/api/v1/alerts': {
                target: process.env.ALERT_SERVICE_URL || 'http://localhost:8082',
                changeOrigin: true,
            },
            '/api': {
                target: process.env.PROXY_TARGET || 'http://localhost:8081',
                changeOrigin: true,
            },
        },
    },
})
