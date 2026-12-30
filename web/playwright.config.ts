import { defineConfig } from '@playwright/test';

// dev サーバーは /api/* を http://localhost:8080 へ中継するので、そこに API のモックを立てる
export default defineConfig({
	testDir: 'tests/e2e',
	testMatch: '**/*.e2e.ts',
	workers: 1,
	use: { baseURL: 'http://localhost:4173' },
	webServer: [
		{
			command: 'node tests/e2e/mock-api.mjs',
			url: 'http://localhost:8080/api/health',
			reuseExistingServer: false
		},
		{
			command: 'pnpm exec vite dev --port 4173 --strictPort',
			url: 'http://localhost:4173',
			reuseExistingServer: false,
			timeout: 120_000
		}
	]
});
