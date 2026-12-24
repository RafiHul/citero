<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		open: boolean;
		title: string;
		subtitle?: string;
		onClose: () => void;
		children: Snippet;
	}

	let { open, title, subtitle, onClose, children }: Props = $props();

	let dialogEl = $state<HTMLDialogElement | null>(null);
	const titleId = `drawer-title-${Math.random().toString(36).slice(2, 9)}`;

	$effect(() => {
		if (!dialogEl) return;
		if (open && !dialogEl.open) {
			dialogEl.showModal();
		} else if (!open && dialogEl.open) {
			dialogEl.close();
		}
	});

	function handleCancel(event: Event): void {
		event.preventDefault();
		onClose();
	}

	function handleBackdropClick(event: MouseEvent): void {
		if (event.target === dialogEl) {
			onClose();
		}
	}
</script>

<dialog
	bind:this={dialogEl}
	aria-labelledby={titleId}
	oncancel={handleCancel}
	onclick={handleBackdropClick}
	class="m-0 ml-auto h-dvh max-h-dvh w-full max-w-xl bg-cream-canvas p-0 text-ink-primary shadow-[-12px_0_36px_-10px_rgb(24_34_30/0.18)]"
>
	<div class="flex h-full flex-col">
		<div
			class="flex items-start justify-between gap-4 border-b border-cream-border bg-cream-surface/60 px-6 py-4"
		>
			<div class="min-w-0">
				<h2 id={titleId} class="truncate text-base font-semibold text-ink-primary">{title}</h2>
				{#if subtitle}
					<p class="mt-0.5 truncate text-xs font-medium text-ink-secondary">{subtitle}</p>
				{/if}
			</div>
			<button
				type="button"
				onclick={onClose}
				aria-label="Close panel"
				class="shrink-0 rounded-lg p-1.5 text-ink-muted transition-colors duration-150 hover:bg-cream-surface hover:text-ink-primary"
			>
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.75"
					class="h-5 w-5"
				>
					<path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
				</svg>
			</button>
		</div>
		<div class="flex-1 overflow-y-auto px-6 py-5">
			{@render children()}
		</div>
	</div>
</dialog>
