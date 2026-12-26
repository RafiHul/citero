<script lang="ts">
	import FormattedAnswer from '#lib/components/chat/FormattedAnswer.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import type { ChatMessage, Citation } from '#lib/types/index.js';
	import { formatCitationBadgeText } from '#lib/utils/chat-format.js';
	import { formatSessionTimestamp } from '#lib/utils/date.js';

	interface Props {
		message: ChatMessage;
		activeChunkId?: string | null;
		onSelectCitation: (citation: Citation) => void;
	}

	let { message, activeChunkId = null, onSelectCitation }: Props = $props();
</script>

{#if message.sender === 'user'}
	<div class="flex justify-end">
		<div
			class="max-w-2xl rounded-2xl border border-cream-border-strong/75 bg-cream-surface px-4 py-3 text-sm leading-relaxed text-ink-primary"
		>
			<p class="whitespace-pre-wrap">{message.content}</p>
		</div>
	</div>
{:else if message.is_grounded}
	<article class="rounded-2xl border border-cream-border bg-white p-5 sm:p-6">
		<header class="mb-3.5 flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<div
					class="flex h-6 w-6 items-center justify-center rounded-lg bg-emerald-brand text-cream-canvas"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						class="h-3.5 w-3.5"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M12 6.042A8.967 8.967 0 0 0 6 3.75c-1.052 0-2.062.18-3 .512v14.25A8.987 8.987 0 0 1 6 18c2.305 0 4.408.867 6 2.292m0-14.25a8.966 8.966 0 0 1 6-2.292c1.052 0 2.062.18 3 .512v14.25A8.987 8.987 0 0 0 18 18a8.967 8.967 0 0 0-6 2.292m0-14.25v14.25"
						/>
					</svg>
				</div>
				<span class="text-xs font-semibold text-ink-primary">SOP Copilot</span>
				<Badge variant="brand">Grounded in SOP</Badge>
			</div>
			<span class="text-xs text-ink-muted tabular-nums">
				{formatSessionTimestamp(message.created_at)}
			</span>
		</header>

		<FormattedAnswer content={message.content} />

		{#if message.citations.length > 0}
			<footer class="mt-5 border-t border-cream-border pt-3.5">
				<p class="mb-2 text-xs font-medium text-ink-secondary">
					Verified SOP Sources ({message.citations.length}) — click to inspect original passage:
				</p>
				<div class="flex flex-wrap gap-2">
					{#each message.citations as citation (citation.chunk_id)}
						<button
							type="button"
							onclick={() => onSelectCitation(citation)}
							class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-left text-xs font-medium transition-colors duration-150 {activeChunkId ===
							citation.chunk_id
								? 'border-emerald-brand bg-emerald-brand text-cream-canvas'
								: 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink hover:border-emerald-brand hover:bg-emerald-brand/15'}"
						>
							<svg
								viewBox="0 0 24 24"
								fill="none"
								stroke="currentColor"
								stroke-width="1.75"
								class="h-3.5 w-3.5 shrink-0"
							>
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z"
								/>
							</svg>
							<span>{formatCitationBadgeText(citation)}</span>
						</button>
					{/each}
				</div>
			</footer>
		{/if}
	</article>
{:else}
	<article class="rounded-2xl border border-gold-border bg-gold-tint p-5 text-gold-ink sm:p-6">
		<header class="mb-3 flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-2">
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.75"
					class="h-5 w-5 shrink-0 text-gold-ink"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z"
					/>
				</svg>
				<span class="text-xs font-semibold text-gold-ink">SOP Copilot</span>
				<Badge variant="warning">Unverified / Outside SOP Scope</Badge>
			</div>
			<span class="text-xs text-gold-ink/80 tabular-nums">
				{formatSessionTimestamp(message.created_at)}
			</span>
		</header>

		<p class="max-w-[70ch] text-sm leading-relaxed whitespace-pre-wrap text-gold-ink">
			{message.content}
		</p>

		<p class="mt-3 border-t border-gold-border/75 pt-2.5 text-xs text-gold-ink/85">
			Copilot only answers from published SOP documents permitted for your role and assigned
			divisions. Confirm directly with your division manager or PIC if an SOP is missing.
		</p>
	</article>
{/if}
