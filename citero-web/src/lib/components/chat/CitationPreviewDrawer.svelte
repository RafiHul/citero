<script lang="ts">
	import { ApiError, getChunkDetailApi } from '#lib/api/index.js';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Drawer from '#lib/components/ui/Drawer.svelte';
	import type { ChunkDetail, Citation } from '#lib/types/index.js';
	import { formatChunkLocation, highlightChunkSegments } from '#lib/utils/chat-format.js';

	interface Props {
		citation: Citation | null;
		onClose: () => void;
	}

	let { citation, onClose }: Props = $props();

	let chunk = $state<ChunkDetail | null>(null);
	let loading = $state(false);
	let errorMsg = $state<string | null>(null);
	let retryNonce = $state(0);

	const segments = $derived(
		chunk ? highlightChunkSegments(chunk.content, citation?.quote ?? '') : []
	);

	const drawerSubtitle = $derived.by(() => {
		const docVersion = chunk?.version ?? citation?.version ?? '';
		const loc = formatChunkLocation(
			chunk?.page_number ?? citation?.page_number ?? null,
			chunk?.section_title ?? citation?.section_title ?? null
		);
		return docVersion ? `Version ${docVersion} • ${loc}` : loc;
	});

	$effect(() => {
		const targetChunkId = citation?.chunk_id;
		const _attempt = retryNonce;
		void _attempt;

		if (!targetChunkId) {
			chunk = null;
			loading = false;
			errorMsg = null;
			return;
		}

		const controller = new AbortController();
		loading = true;
		errorMsg = null;
		chunk = null;

		void getChunkDetailApi(targetChunkId, controller.signal)
			.then((detail) => {
				if (!controller.signal.aborted) {
					chunk = detail;
				}
			})
			.catch((err: unknown) => {
				if (controller.signal.aborted) {
					return;
				}
				if (err instanceof ApiError) {
					if (err.status === 404) {
						errorMsg =
							'This SOP excerpt is no longer available or its access permissions have changed.';
					} else {
						errorMsg = err.message;
					}
				} else {
					errorMsg = 'Unable to load source excerpt.';
				}
			})
			.finally(() => {
				if (!controller.signal.aborted) {
					loading = false;
				}
			});

		return () => {
			controller.abort();
		};
	});
</script>

<Drawer
	open={Boolean(citation)}
	title={chunk?.document_title ?? citation?.document_title ?? 'SOP Citation Preview'}
	subtitle={drawerSubtitle}
	{onClose}
>
	{#if loading}
		<div class="space-y-4" aria-label="Loading SOP source excerpt">
			<div class="h-16 animate-pulse rounded-xl bg-cream-surface"></div>
			<div class="space-y-2.5 rounded-2xl border border-cream-border bg-white p-5">
				<div class="h-4 w-5/6 animate-pulse rounded bg-cream-border"></div>
				<div class="h-4 w-full animate-pulse rounded bg-cream-surface"></div>
				<div class="h-4 w-11/12 animate-pulse rounded bg-cream-surface"></div>
				<div class="h-4 w-4/5 animate-pulse rounded bg-cream-border"></div>
				<div class="h-4 w-3/4 animate-pulse rounded bg-cream-surface"></div>
			</div>
		</div>
	{:else if errorMsg}
		<div
			role="alert"
			class="rounded-2xl border border-rose-200 bg-rose-50 p-5 text-sm text-rose-900"
		>
			<p class="font-semibold">Could not load SOP excerpt</p>
			<p class="mt-1 text-rose-800">{errorMsg}</p>
			<button
				type="button"
				onclick={() => (retryNonce += 1)}
				class="mt-3 rounded-xl border border-rose-300 bg-white px-3.5 py-1.5 text-xs font-semibold text-rose-900 transition-colors duration-150 hover:bg-rose-100/60"
			>
				Try again
			</button>
		</div>
	{:else if chunk && citation}
		<div class="space-y-4">
			<div class="flex flex-wrap items-center gap-2">
				<Badge variant="brand">Official SOP Source</Badge>
				<span
					class="rounded-md border border-cream-border bg-cream-surface px-2 py-0.5 font-mono text-xs font-medium text-ink-primary"
				>
					{chunk.version}
				</span>
				<span class="text-xs font-medium text-ink-secondary">
					{formatChunkLocation(chunk.page_number, chunk.section_title)}
				</span>
			</div>

			{#if citation.quote.trim()}
				<div
					class="rounded-xl border border-gold-border bg-gold-tint px-4 py-3 text-xs text-gold-ink"
				>
					<p class="font-semibold">Verified cited quote</p>
					<p class="mt-1 leading-relaxed">“{citation.quote.trim()}”</p>
				</div>
			{/if}

			<div>
				<p class="mb-2 text-xs font-semibold text-ink-secondary">
					Full Source Chunk (highlighted passage)
				</p>
				<div
					class="rounded-2xl border border-cream-border bg-white p-5 text-sm leading-relaxed whitespace-pre-wrap text-ink-primary"
				>
					{#each segments as segment (segment.id)}
						{#if segment.highlighted}
							<mark class="rounded bg-gold-accent/35 px-1 py-0.5 font-medium text-ink-primary">
								{segment.text}
							</mark>
						{:else}{segment.text}{/if}
					{/each}
				</div>
			</div>
		</div>
	{/if}
</Drawer>
