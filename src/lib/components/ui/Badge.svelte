<script lang="ts">
	import type { Snippet } from 'svelte';

	export type BadgeVariant = 'neutral' | 'brand' | 'success' | 'warning' | 'danger';

	interface Props {
		variant?: BadgeVariant;
		class?: string;
		children: Snippet;
	}

	let { variant = 'neutral', class: className = '', children }: Props = $props();

	const variantClasses: Record<BadgeVariant, string> = {
		neutral: 'border-cream-border bg-cream-surface text-ink-secondary',
		brand: 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink',
		success: 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink',
		warning: 'border-gold-border bg-gold-tint text-gold-ink',
		danger: 'border-rose-200 bg-rose-50 text-rose-900'
	};
</script>

<span
	class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium {variantClasses[
		variant
	]} {className}"
>
	{@render children()}
</span>
