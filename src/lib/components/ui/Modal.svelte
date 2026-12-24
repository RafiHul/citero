<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		open: boolean;
		title: string;
		description?: string;
		busy?: boolean;
		maxWidthClass?: string;
		onClose: () => void;
		children: Snippet;
	}

	let {
		open,
		title,
		description,
		busy = false,
		maxWidthClass = 'max-w-lg',
		onClose,
		children
	}: Props = $props();

	let dialogEl = $state<HTMLDialogElement | null>(null);
	const titleId = `modal-title-${Math.random().toString(36).slice(2, 9)}`;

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
		if (!busy) {
			onClose();
		}
	}

	function handleBackdropClick(event: MouseEvent): void {
		if (!busy && event.target === dialogEl) {
			onClose();
		}
	}
</script>

<dialog
	bind:this={dialogEl}
	aria-labelledby={titleId}
	oncancel={handleCancel}
	onclick={handleBackdropClick}
	class="m-auto w-[calc(100%-2rem)] {maxWidthClass} rounded-2xl bg-cream-canvas p-0 text-ink-primary shadow-[0_16px_40px_-10px_rgb(24_34_30/0.22)]"
>
	<div class="flex items-start justify-between gap-4 border-b border-cream-border px-6 py-4">
		<div>
			<h2 id={titleId} class="text-base font-semibold text-ink-primary">{title}</h2>
			{#if description}
				<p class="mt-1 text-sm text-ink-secondary">{description}</p>
			{/if}
		</div>
		<button
			type="button"
			disabled={busy}
			onclick={onClose}
			aria-label="Close dialog"
			class="rounded-lg p-1.5 text-ink-muted transition-colors duration-150 hover:bg-cream-surface hover:text-ink-primary disabled:opacity-40"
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
	<div class="px-6 py-5">
		{@render children()}
	</div>
</dialog>
