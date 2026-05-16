import { defineConfig } from 'vitest/config';

// Minimal Vitest config: this app only unit-tests pure helpers in
// apps/web/lib at the moment (auth-refresh, etc.). No DOM, no JSX, no
// Next.js runtime — so we skip @vitejs/plugin-react and jsdom/happy-dom.
// Add them here when a component or page-render test lands.
export default defineConfig({
  test: {
    include: ['lib/**/*.test.ts'],
  },
});
