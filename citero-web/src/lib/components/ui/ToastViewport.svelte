<script lang="ts">
	import { toast, type ToastVariant } from '#lib/state/toast.svelte.js';

	const containerStyles: Record<ToastVariant, string> = {
		success: 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink',
		error: 'border-rose-200 bg-rose-50 text-rose-950',
		info: 'border-gold-border bg-gold-tint text-gold-ink'
	};
</script>

<div
	aria-live="polite"
	aria-atomic="false"
	class="pointer-events-none fixed right-4 bottom-4 z-50 flex w-full max-w-sm flex-col gap-2.5"
>
	{#each toast.items as item (item.id)}
		<div
			role="status"
			class="pointer-events-auto flex items-start justify-between gap-3 rounded-xl border px-4 py-3 text-sm font-medium {containerStyles[
				item.variant
			]}"
		>
			<div class="flex items-start gap-2.5">
				{#if item.variant === 'success'}
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="mt-0.5 h-4 w-4 shrink-0 text-emerald-brand"
					>
						<path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" />
					</svg>
				{:else if item.variant === 'error'}
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="mt-0.5 h-4 w-4 shrink-0 text-rose-700"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z"
						/>
					</svg>
				{:else}
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="mt-0.5 h-4 w-4 shrink-0 text-gold-ink"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="m11.25 11.25.041-.02a.75.75 0 0 1 1.063.852l-.708 2.836a.75.75 0 0 0 1.063.853l.041-.021M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9-3.75h.008v.008H12V8.25Z"
						/>
					</svg>
				{/if}
				<p class="leading-snug">{item.message}</p>
			</div>
			<button
				type="button"
				onclick={() => toast.dismiss(item.id)}
				aria-label="Dismiss notification"
				class="shrink-0 rounded-md p-0.5 opacity-70 transition-opacity duration-150 hover:opacity-100"
			>
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.75"
					class="h-4 w-4"
				>
					<path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
				</svg>
			</button>
		</div>
	{/each}
</div>
