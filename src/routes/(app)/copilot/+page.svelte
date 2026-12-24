<script lang="ts">
	import Badge from '#lib/components/ui/Badge.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
</script>

<svelte:head>
	<title>Ask Copilot — Citero</title>
</svelte:head>

<div class="mx-auto max-w-3xl px-6 py-12">
	<div
		class="flex items-center justify-between gap-4 rounded-2xl border border-cream-border bg-white p-6"
	>
		<div>
			<div class="flex items-center gap-2.5">
				<h1 class="text-xl font-semibold text-ink-primary">
					{authState.organization?.name ?? 'Workspace'}
				</h1>
				<Badge variant="brand">{authState.user?.role === 'admin' ? 'Admin' : 'Staff'}</Badge>
			</div>
			<p class="mt-1 text-sm text-ink-secondary">
				Signed in as {authState.user?.name} ({authState.user?.email})
			</p>
		</div>
		<button
			type="button"
			onclick={() => void authState.logout()}
			class="rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2 text-sm font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-border/60"
		>
			Sign out
		</button>
	</div>
</div>
