<script lang="ts">
	import { ApiError, createDivisionApi } from '#lib/api/index.js';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { DivisionItem } from '#lib/types/index.js';

	interface Props {
		divisions: DivisionItem[];
		loading: boolean;
		onCreated: (division: DivisionItem) => void;
	}

	let { divisions, loading, onCreated }: Props = $props();

	let newDivisionName = $state('');
	let creating = $state(false);
	let errorMsg = $state('');

	async function handleCreateDivision(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (creating) {
			return;
		}

		errorMsg = '';
		const cleanName = newDivisionName.trim();
		if (!cleanName) {
			errorMsg = 'Enter a division name before adding.';
			return;
		}
		if (cleanName.length > 100) {
			errorMsg = 'Division name must be 100 characters or fewer.';
			return;
		}

		creating = true;
		try {
			const created = await createDivisionApi({ name: cleanName });
			newDivisionName = '';
			onCreated(created);
			toast.success(`Division "${created.name}" created.`);
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'CONFLICT') {
					errorMsg = 'A division with this name already exists in your workspace.';
				} else if (err.code === 'VALIDATION_ERROR' && err.fieldErrors.name) {
					errorMsg = err.fieldErrors.name;
				} else {
					errorMsg = err.message;
				}
			} else {
				errorMsg = 'Network error while creating division.';
			}
		} finally {
			creating = false;
		}
	}
</script>

<section
	aria-labelledby="divisions-heading"
	class="rounded-2xl border border-cream-border bg-white p-6"
>
	<div class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<div class="flex items-center gap-2.5">
				<h2 id="divisions-heading" class="text-base font-semibold text-ink-primary">
					Company Divisions
				</h2>
				{#if !loading}
					<span
						class="rounded-full border border-cream-border bg-cream-surface px-2.5 py-0.5 text-xs font-medium text-ink-secondary tabular-nums"
					>
						{divisions.length}
					</span>
				{/if}
			</div>
			<p class="mt-1 text-sm text-ink-secondary">
				Define operational departments for division-restricted SOPs. Members can belong to multiple
				divisions at once.
			</p>
		</div>
	</div>

	<form onsubmit={handleCreateDivision} novalidate class="mt-4">
		<div class="flex flex-col gap-2.5 sm:flex-row sm:items-start">
			<div class="flex-1">
				<label for="new-division-name" class="sr-only">Division name</label>
				<input
					id="new-division-name"
					type="text"
					maxlength="100"
					placeholder="e.g., Customer Support, Finance, Clinical Operations"
					bind:value={newDivisionName}
					oninput={() => {
						if (errorMsg) errorMsg = '';
					}}
					aria-invalid={Boolean(errorMsg)}
					class="block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
				/>
			</div>
			<button
				type="submit"
				disabled={creating}
				class="inline-flex shrink-0 items-center justify-center gap-2 rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2.5 text-sm font-semibold text-ink-primary transition-colors duration-150 hover:bg-cream-border/60 disabled:cursor-not-allowed disabled:opacity-55"
			>
				{#if creating}
					<Spinner size="sm" />
					<span>Adding...</span>
				{:else}
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="h-4 w-4 text-emerald-brand"
					>
						<path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
					</svg>
					<span>Add Division</span>
				{/if}
			</button>
		</div>

		{#if errorMsg}
			<p class="mt-1.5 text-xs font-medium text-rose-700">{errorMsg}</p>
		{/if}
	</form>

	<div class="mt-5 border-t border-cream-border pt-4">
		{#if loading}
			<div class="flex flex-wrap gap-2" aria-label="Loading divisions">
				<div class="h-8 w-28 animate-pulse rounded-full bg-cream-surface"></div>
				<div class="h-8 w-36 animate-pulse rounded-full bg-cream-surface"></div>
				<div class="h-8 w-24 animate-pulse rounded-full bg-cream-surface"></div>
			</div>
		{:else if divisions.length === 0}
			<p class="text-sm text-ink-muted">
				No divisions created yet. Add your first department above to scope division-specific SOPs
				and team access.
			</p>
		{:else}
			<ul class="flex flex-wrap gap-2" aria-label="Existing divisions">
				{#each divisions as division (division.id)}
					<li
						class="inline-flex items-center gap-1.5 rounded-full border border-cream-border-strong/75 bg-cream-surface px-3 py-1 text-xs font-medium text-ink-primary"
					>
						<span class="h-1.5 w-1.5 rounded-full bg-emerald-brand"></span>
						<span>{division.name}</span>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</section>
