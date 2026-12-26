<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		heading: string;
		subheading: string;
		footer: Snippet;
		children: Snippet;
	}

	let { heading, subheading, footer, children }: Props = $props();
</script>

<div class="grid min-h-dvh bg-cream-canvas lg:grid-cols-12">
	<aside
		class="hidden flex-col justify-between bg-emerald-brand p-10 text-cream-canvas lg:col-span-5 lg:flex xl:p-12"
	>
		<div class="flex items-center gap-3">
			<div
				class="flex h-9 w-9 items-center justify-center rounded-xl bg-cream-canvas text-emerald-brand"
			>
				<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-5 w-5">
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M12 6.042A8.967 8.967 0 0 0 6 3.75c-1.052 0-2.062.18-3 .512v14.25A8.987 8.987 0 0 1 6 18c2.305 0 4.408.867 6 2.292m0-14.25a8.966 8.966 0 0 1 6-2.292c1.052 0 2.062.18 3 .512v14.25A8.987 8.987 0 0 0 18 18a8.967 8.967 0 0 0-6 2.292m0-14.25v14.25"
					/>
				</svg>
			</div>
			<span class="text-lg font-semibold tracking-tight text-cream-canvas">Citero</span>
		</div>

		<div class="my-10 space-y-6">
			<h2 class="text-2xl leading-snug font-semibold tracking-tight text-cream-canvas">
				Operational answers strictly grounded in your official company SOPs.
			</h2>
			<p class="max-w-md text-sm leading-relaxed text-cream-surface/90">
				Every query is pre-filtered by role and division permissions before retrieval, complete with
				verifiable page citations your team can inspect in one click.
			</p>

			<div class="rounded-2xl border border-cream-canvas/20 bg-cream-canvas p-5 text-ink-primary">
				<div class="flex items-center justify-between gap-2 text-xs font-medium text-ink-secondary">
					<span>Verified Grounded Response (Illustrative)</span>
					<span
						class="rounded-full border border-emerald-brand/25 bg-emerald-tint px-2.5 py-0.5 text-emerald-ink"
					>
						Division: Customer Support
					</span>
				</div>
				<p class="mt-3 text-sm leading-relaxed text-ink-primary">
					Cancellations requested <strong>24 hours prior to a scheduled appointment</strong> qualify
					for a <strong>50% refund</strong> once payment proof is verified.
				</p>
				<div
					class="mt-3.5 rounded-xl border border-gold-border bg-gold-tint px-3.5 py-2.5 text-xs leading-relaxed text-gold-ink"
				>
					“Cancellations submitted at least 24 hours before the scheduled procedure are eligible for
					a 50% refund.”
				</div>
				<div class="mt-3 flex items-center gap-2">
					<span
						class="inline-flex items-center gap-1.5 rounded-full border border-emerald-brand/25 bg-emerald-tint px-3 py-1 text-xs font-medium text-emerald-ink"
					>
						<svg
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="1.75"
							class="h-3.5 w-3.5"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z"
							/>
						</svg>
						Patient Service SOP v2.0 • Page 4
					</span>
				</div>
			</div>
		</div>

		<p class="text-xs text-cream-surface/80">
			Strict multi-tenant isolation • Zero guesswork outside published documents
		</p>
	</aside>

	<main class="flex flex-col justify-center px-6 py-12 sm:px-12 lg:col-span-7 lg:px-16">
		<div class="mx-auto w-full max-w-md">
			<div class="mb-8 flex items-center gap-2.5 lg:hidden">
				<div
					class="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-brand text-cream-canvas"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						class="h-4 w-4"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M12 6.042A8.967 8.967 0 0 0 6 3.75c-1.052 0-2.062.18-3 .512v14.25A8.987 8.987 0 0 1 6 18c2.305 0 4.408.867 6 2.292m0-14.25a8.966 8.966 0 0 1 6-2.292c1.052 0 2.062.18 3 .512v14.25A8.987 8.987 0 0 0 18 18a8.967 8.967 0 0 0-6 2.292m0-14.25v14.25"
						/>
					</svg>
				</div>
				<span class="text-base font-semibold text-ink-primary">Citero</span>
			</div>

			<header class="mb-7">
				<h1 class="text-2xl font-semibold tracking-tight text-ink-primary">{heading}</h1>
				<p class="mt-1.5 text-sm leading-relaxed text-ink-secondary">{subheading}</p>
			</header>

			<div class="rounded-2xl border border-cream-border bg-white p-6 sm:p-7">
				{@render children()}
			</div>

			<div class="mt-6 text-center text-sm text-ink-secondary">
				{@render footer()}
			</div>
		</div>
	</main>
</div>
