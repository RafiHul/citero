<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { authState } from '#lib/state/auth.svelte.js';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	$effect(() => {
		if (authState.initialized && authState.isAuthenticated && !authState.isAdmin) {
			toast.info('That page is restricted to organization Admins.');
			void goto(resolve('/(app)/copilot'), { replaceState: true });
		}
	});
</script>

{#if authState.isAdmin}
	{@render children()}
{/if}
