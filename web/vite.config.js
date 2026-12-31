import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

// Version als einzige Quelle der Wahrheit: VERSION-Datei im Repo-Root.
// Wird als __APP_VERSION__ in den Bundle injiziert (siehe lib/version.js)
// und von android/app/build.gradle als versionName gelesen.
const appVersion = readFileSync(
	fileURLToPath(new URL('../VERSION', import.meta.url)),
	'utf8'
).trim()

// https://vite.dev/config/
export default defineConfig({
	plugins: [svelte()],
	define: {
		__APP_VERSION__: JSON.stringify(appVersion),
	},
	server: {
		// Dev-Proxy: API-Requests zum Go-Backend (make run / go run).
		proxy: {
			'/api': 'http://localhost:8080',
			'/healthz': 'http://localhost:8080',
		},
	},
	build: {
		outDir: 'dist',
		emptyOutDir: true,
	},
})
