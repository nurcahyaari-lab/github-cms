import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  build: {
    emptyOutDir: true,
    // The editor (TipTap + ProseMirror + markdown-it) is big; fine for an admin tool.
    chunkSizeWarningLimit: 800,
    rollupOptions: {
      output: {
        // Split big libraries so browsers cache them between releases.
        manualChunks: (id) => {
          if (/node_modules\/(@tiptap|prosemirror|tiptap-markdown|markdown-it|linkifyjs)/.test(id)) return 'editor'
          if (/node_modules\/(react|react-dom|react-router|react-router-dom|scheduler)\//.test(id)) return 'react'
        },
      },
    },
  },
  server: {
    // In dev, the Go server runs on :8080.
    proxy: { '/api': 'http://localhost:8080', '/uploads': 'http://localhost:8080' },
  },
})
