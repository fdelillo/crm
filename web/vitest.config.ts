import { fileURLToPath, URL } from 'node:url'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  test: {
    environment: 'jsdom',
    environmentOptions: { jsdom: { url: 'https://localhost:5173/' } },
    setupFiles: ['./src/test/setup.ts'],
    // The 16-worker full-suite run starved normal router/MSW interactions past 5s.
    // This gives tests room under load; genuinely hung tests now take up to 15s to fail.
    testTimeout: 15_000,
    include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.mjs'],
    typecheck: {
      tsconfig: 'tsconfig.app.json',
      include: ['src/**/*.test-d.ts'],
    },
    clearMocks: true,
    restoreMocks: true,
  },
})
