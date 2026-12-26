<script lang="ts">
	import { type InlineToken, parseAnswerBlocks } from '#lib/utils/chat-format.js';

	interface Props {
		content: string;
	}

	let { content }: Props = $props();

	const blocks = $derived(parseAnswerBlocks(content));
</script>

{#snippet renderInline(tokens: InlineToken[])}
	{#each tokens as token (token.id)}
		{#if token.kind === 'bold'}
			<strong class="font-semibold text-ink-primary">{token.value}</strong>
		{:else if token.kind === 'code'}
			<code
				class="rounded border border-cream-border bg-cream-surface px-1.5 py-0.5 font-mono text-xs text-ink-primary"
			>
				{token.value}
			</code>
		{:else}
			{token.value}
		{/if}
	{/each}
{/snippet}

<div class="max-w-[70ch] space-y-3 text-sm leading-relaxed text-ink-primary">
	{#each blocks as block (block.id)}
		{#if block.kind === 'heading' && block.tokens}
			<h3 class="pt-1 text-sm font-semibold text-ink-primary">
				{@render renderInline(block.tokens)}
			</h3>
		{:else if block.kind === 'ul' && block.items}
			<ul class="list-disc space-y-1.5 pl-5 marker:text-emerald-brand">
				{#each block.items as item (item.id)}
					<li class="pl-0.5">{@render renderInline(item.tokens)}</li>
				{/each}
			</ul>
		{:else if block.kind === 'ol' && block.items}
			<ol class="list-decimal space-y-1.5 pl-5 marker:font-semibold marker:text-emerald-brand">
				{#each block.items as item (item.id)}
					<li class="pl-0.5">{@render renderInline(item.tokens)}</li>
				{/each}
			</ol>
		{:else if block.tokens}
			<p>{@render renderInline(block.tokens)}</p>
		{/if}
	{/each}
</div>
