import process from 'node:process'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// адрес backend для proxy /api и /media (dev + preview);
// в Docker задаётся через BACKEND_URL (docker-compose.yaml -> http://server:8000)
const backend = process.env.BACKEND_URL || 'http://localhost:8000'

const proxy = {
    '/api': backend,
    '/media': backend,
}

export default defineConfig({
    plugins: [react()],
    server: { proxy },
    preview: { proxy },
})
