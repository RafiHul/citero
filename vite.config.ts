import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-auto';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

type CspSource = NonNullable<
	NonNullable<NonNullable<Parameters<typeof sveltekit>[0]>['csp']>['directives']
>['connect-src'] extends Array<infer S> | undefined
	? S
	: never;

function resolveApiOrigin(): CspSource {
	const raw = (process.env.PUBLIC_API_BASE_URL || 'http://localhost:8080').trim();
	try {
		const origin = new URL(raw).origin;
		if (origin.startsWith('https://') || origin.startsWith('http://')) {
			return origin as CspSource;
		}
	} catch {
		return 'http://localhost:8080';
	}
	return 'http://localhost:8080';
}

const apiOrigin = resolveApiOrigin();

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter(),
			csp: {
				mode: 'auto',
				directives: {
					'default-src': ['self'],
					'script-src': ['self'],
					'style-src': ['self', 'unsafe-inline'],
					'img-src': ['self', 'data:'],
					'font-src': ['self', 'data:'],
					'connect-src': ['self', apiOrigin],
					'object-src': ['none'],
					'base-uri': ['self'],
					'form-action': ['self'],
					'frame-ancestors': ['none']
				}
			}
		})
	]
});
