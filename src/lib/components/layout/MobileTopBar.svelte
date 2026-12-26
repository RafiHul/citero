<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { authState } from '#lib/state/auth.svelte.js';
	import { sessionsState } from '#lib/state/sessions.svelte.js';

	interface Props {
		onOpenMenu: () => void;
	}

	let { onOpenMenu }: Props = $props();

	const activeTitle = $derived.by(() => {
		const path = page.url.pathname;
		if (path.startsWith('/admin/documents')) {
			return 'SOP Documents';
		}
		if (path.startsWith('/admin/team')) {
			return 'Team & Divisions';
		}
		if (path.startsWith('/admin/settings')) {
			return 'LLM Settings';
		}
		return sessionsState.activeSession?.title || 'Ask Copilot';
	});

	async function handleQuickNewChat(): Promise<void> {
		sessionsState.startNewChat();
		if (page.url.pathname !== '/copilot') {
			await goto(resolve('/(app)/copilot'));
		}
	}
</script>

<header
	class="sticky top-0 z-30 flex items-center justify-between gap-3 border-b border-cream-border bg-cream-surface px-4 py-3 lg:hidden"
>
	<div class="flex min-w-0 items-center gap-2.5">
		<button
			type="button"
			onclick={onOpenMenu}
			aria-label="Open navigation menu"
			class="rounded-xl border border-cream-border-strong/75 bg-cream-canvas p-2 text-ink-primary transition-colors duration-150 hover:bg-white"
		>
			<svg
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="1.75"
				class="h-5 w-5"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					d="M3.75 6.75h16.5M3.75 12h16.5m-16.5 5.25h16.5"
				/>
			</svg>
		</button>

		<div class="min-w-0">
			<p class="truncate text-sm font-semibold text-ink-primary">{activeTitle}</p>
			<p class="truncate text-[11px] font-medium text-ink-secondary">
				{authState.organization?.name ?? 'Citero'}
			</p>
		</div>
	</div>

	<button
		type="button"
		onclick={() => void handleQuickNewChat()}
		aria-label="Start a new chat"
		class="inline-flex shrink-0 items-center gap-1.5 rounded-xl bg-emerald-brand px-3 py-2 text-xs font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover"
	>
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" class="h-4 w-4">
			<path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
		</svg>
		<span>New</span>
	</button>
</header>
