<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { authState } from '#lib/state/auth.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	$effect(() => {
		void authState.init().then(() => {
			if (!authState.isAuthenticated) {
				void goto(resolve('/login'), { replaceState: true });
			}
		});
	});
</script>

{#if !authState.initialized}
	<div class="grid min-h-dvh bg-cream-canvas lg:grid-cols-[17rem_1fr]">
		<div class="hidden border-r border-cream-border bg-cream-surface p-5 lg:block">
			<div class="h-7 w-28 animate-pulse rounded-lg bg-cream-border"></div>
			<div class="mt-6 h-10 w-full animate-pulse rounded-xl bg-cream-border"></div>
			<div class="mt-6 space-y-2.5">
				<div class="h-8 w-full animate-pulse rounded-lg bg-cream-border/70"></div>
				<div class="h-8 w-5/6 animate-pulse rounded-lg bg-cream-border/70"></div>
				<div class="h-8 w-4/6 animate-pulse rounded-lg bg-cream-border/70"></div>
			</div>
		</div>
		<div class="p-8">
			<div class="h-7 w-48 animate-pulse rounded-lg bg-cream-border"></div>
			<div class="mt-4 h-36 max-w-2xl animate-pulse rounded-2xl bg-cream-surface"></div>
		</div>
	</div>
{:else if authState.isAuthenticated}
	{@render children()}
{/if}
