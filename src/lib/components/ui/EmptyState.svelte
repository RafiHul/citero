<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		description: string;
		icon?: Snippet;
		action?: Snippet;
	}

	let { title, description, icon, action }: Props = $props();
</script>

<div
	class="flex flex-col items-center justify-center rounded-2xl border border-cream-border bg-white px-6 py-12 text-center"
>
	{#if icon}
		<div
			class="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-cream-surface text-emerald-brand"
		>
			{@render icon()}
		</div>
	{/if}
	<h3 class="text-base font-semibold text-ink-primary">{title}</h3>
	<p class="mt-1.5 max-w-md text-sm leading-relaxed text-ink-secondary">{description}</p>
	{#if action}
		<div class="mt-5">
			{@render action()}
		</div>
	{/if}
</div>
