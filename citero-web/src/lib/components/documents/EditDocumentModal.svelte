<script lang="ts">
	import { ApiError, updateDocumentApi } from '#lib/api/index.js';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { toast } from '#lib/state/toast.svelte.js';
	import type {
		AccessLevel,
		DivisionItem,
		DocumentItem,
		DocumentStatus,
		FieldErrors
	} from '#lib/types/index.js';

	interface Props {
		document: DocumentItem | null;
		divisions: DivisionItem[];
		onClose: () => void;
		onUpdated: (doc: DocumentItem) => void;
	}

	let { document, divisions, onClose, onUpdated }: Props = $props();

	let title = $state('');
	let version = $state('');
	let accessLevel = $state<AccessLevel>('all_staff');
	let divisionId = $state('');
	let status = $state<DocumentStatus>('draft');

	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});

	$effect(() => {
		if (document) {
			title = document.title;
			version = document.version;
			accessLevel = document.access_level;
			divisionId = document.division?.id ?? divisions[0]?.id ?? '';
			status = document.status;
			formError = '';
			fieldErrors = {};
		}
	});

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (!document || submitting) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const cleanTitle = title.trim();
		const cleanVersion = version.trim();
		const localErrors: FieldErrors = {};

		if (!cleanTitle) {
			localErrors.title = 'Document title is required.';
		} else if (cleanTitle.length > 255) {
			localErrors.title = 'Document title must be 255 characters or fewer.';
		}

		if (!cleanVersion) {
			localErrors.version = 'Version is required.';
		} else if (cleanVersion.length > 50) {
			localErrors.version = 'Version must be 50 characters or fewer.';
		}

		if (accessLevel === 'division_only' && !divisionId) {
			localErrors.division_id = 'Select a target division for division-restricted SOPs.';
		}

		if (Object.keys(localErrors).length > 0) {
			fieldErrors = localErrors;
			return;
		}

		submitting = true;
		try {
			const updated = await updateDocumentApi(document.id, {
				title: cleanTitle,
				version: cleanVersion,
				access_level: accessLevel,
				division_id: accessLevel === 'division_only' ? divisionId : '',
				status
			});
			toast.success(`Updated "${updated.title}".`);
			onUpdated(updated);
			onClose();
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
				} else {
					formError = err.message;
				}
			} else {
				formError = 'Network error while updating SOP metadata.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<Modal
	open={Boolean(document)}
	title="Edit SOP Metadata"
	description="Update title, version, access permissions, or publication status."
	busy={submitting}
	maxWidthClass="max-w-lg"
	{onClose}
>
	{#if document}
		{#if formError}
			<div
				role="alert"
				class="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
			>
				{formError}
			</div>
		{/if}

		<form onsubmit={handleSubmit} novalidate class="space-y-4">
			<div
				class="flex items-center gap-2.5 rounded-xl border border-cream-border bg-cream-surface/75 px-3.5 py-2.5 text-xs text-ink-secondary"
			>
				<span
					class="rounded border border-cream-border-strong bg-white px-1.5 py-0.5 font-mono font-semibold text-ink-primary uppercase"
				>
					{document.file_type}
				</span>
				<span class="truncate font-medium text-ink-primary">{document.file_name}</span>
			</div>

			<div class="grid gap-4 sm:grid-cols-3">
				<div class="sm:col-span-2">
					<label for="edit-doc-title" class="block text-sm font-medium text-ink-primary">
						Document Title
					</label>
					<input
						id="edit-doc-title"
						type="text"
						maxlength="255"
						bind:value={title}
						aria-invalid={Boolean(fieldErrors.title)}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
					/>
					{#if fieldErrors.title}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.title}</p>
					{/if}
				</div>

				<div>
					<label for="edit-doc-version" class="block text-sm font-medium text-ink-primary">
						Version
					</label>
					<input
						id="edit-doc-version"
						type="text"
						maxlength="50"
						bind:value={version}
						aria-invalid={Boolean(fieldErrors.version)}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 font-mono text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
					/>
					{#if fieldErrors.version}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.version}</p>
					{/if}
				</div>
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div>
					<label for="edit-doc-access" class="block text-sm font-medium text-ink-primary">
						Access Level
					</label>
					<select
						id="edit-doc-access"
						bind:value={accessLevel}
						onchange={() => {
							if (accessLevel === 'division_only' && !divisionId && divisions[0]) {
								divisionId = divisions[0].id;
							}
						}}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
					>
						<option value="all_staff">All Staff</option>
						<option value="division_only">Division Only</option>
						<option value="manager_only">Admin Only</option>
					</select>
					{#if fieldErrors.access_level}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.access_level}</p>
					{/if}
				</div>

				<div>
					<label for="edit-doc-status" class="block text-sm font-medium text-ink-primary">
						Publication Status
					</label>
					<select
						id="edit-doc-status"
						bind:value={status}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
					>
						<option value="draft">Draft</option>
						<option value="published">Published</option>
					</select>
					{#if fieldErrors.status}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.status}</p>
					{/if}
				</div>
			</div>

			{#if accessLevel === 'division_only'}
				<div>
					<label for="edit-doc-division" class="block text-sm font-medium text-ink-primary">
						Target Division
					</label>
					{#if divisions.length === 0}
						<p
							class="mt-1.5 rounded-xl border border-gold-border bg-gold-tint px-3.5 py-2.5 text-xs leading-relaxed text-gold-ink"
						>
							No divisions exist yet. Create a division in <strong>Team & Divisions</strong> first.
						</p>
					{:else}
						<select
							id="edit-doc-division"
							bind:value={divisionId}
							aria-invalid={Boolean(fieldErrors.division_id)}
							class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
						>
							<option value="" disabled>Select a division...</option>
							{#each divisions as division (division.id)}
								<option value={division.id}>{division.name}</option>
							{/each}
						</select>
					{/if}
					{#if fieldErrors.division_id}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.division_id}</p>
					{/if}
				</div>
			{/if}

			<div class="flex items-center justify-end gap-2.5 border-t border-cream-border pt-4">
				<button
					type="button"
					disabled={submitting}
					onclick={onClose}
					class="rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2 text-sm font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-border/60 disabled:opacity-50"
				>
					Cancel
				</button>
				<button
					type="submit"
					disabled={submitting || (accessLevel === 'division_only' && divisions.length === 0)}
					class="inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover disabled:cursor-not-allowed disabled:opacity-55"
				>
					{#if submitting}
						<Spinner size="sm" />
						<span>Saving...</span>
					{:else}
						<span>Save Changes</span>
					{/if}
				</button>
			</div>
		</form>
	{/if}
</Modal>
