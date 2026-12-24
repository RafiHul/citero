<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';

	$effect(() => {
		void authState.init().then(() => {
			if (authState.isAuthenticated) {
				void goto(resolve('/(app)/copilot'), { replaceState: true });
			} else {
				void goto(resolve('/login'), { replaceState: true });
			}
		});
	});
</script>

<div class="flex min-h-dvh items-center justify-center bg-cream-canvas text-ink-secondary">
	<div class="flex items-center gap-3 text-sm font-medium">
		<Spinner size="md" class="text-emerald-brand" />
		<span>Loading your Citero session...</span>
	</div>
</div>
