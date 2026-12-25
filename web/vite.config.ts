import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

const pagesThatMakeCodeCommon = 25;

export default defineConfig(({ mode }) => {
	const env = loadEnv(mode, '.', ['NORN_']);

	const api = env.NORN_DEV_API_ORIGIN ?? 'http://127.0.0.1:8080';
	const port = Number(env.NORN_DEV_PORT ?? 5174);

	const proxy = {
		'/v1': {
			target: api,
			changeOrigin: true,
			proxyTimeout: 0,
			timeout: 0
		},
		'/mcp': {
			target: api,
			changeOrigin: true
		},
		'/oauth': {
			target: api,
			changeOrigin: true
		},
		'/.well-known': {
			target: api,
			changeOrigin: true
		}
	};

	return {
		environments: {
			client: {
				build: {
					rolldownOptions: {
						output: {
							codeSplitting: {
								groups: [
									{ name: 'icons', test: /@lucide[\\/]svelte/, minShareCount: 2 },
									{ name: 'common', minShareCount: pagesThatMakeCodeCommon }
								]
							}
						}
					}
				}
			}
		},
		ssr: {
			noExternal: ['morphicons']
		},
		server: {
			port,
			strictPort: true,
			allowedHosts: true,
			proxy
		},
		preview: {
			port: Number(env.NORN_PREVIEW_PORT ?? 4173),
			strictPort: true,
			allowedHosts: true,
			proxy
		},
		plugins: [
			tailwindcss(),
			sveltekit({
				experimental: {
					remoteFunctions: true
				},
				compilerOptions: {
					experimental: {
						async: true
					},
					// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
					runes: ({ filename }) => filename.split(/[/\\]/).includes('node_modules') ? undefined : true
				},
				adapter: adapter()
			})
		]
	};
});
