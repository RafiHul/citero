<script lang="ts">
	import { ApiError, uploadDocumentApi } from '#lib/api/index.js';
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
	import {
		extractFileExtension,
		formatFileSize,
		MAX_UPLOAD_MEGABYTES,
		suggestTitleFromFileName,
		validateSopFile
	} from '#lib/utils/documents.js';

	interface Props {
		open: boolean;
		divisions: DivisionItem[];
		onClose: () => void;
		onUploaded: (doc: DocumentItem) => void;
	}

	let { open, divisions, onClose, onUploaded }: Props = $props();

	let selectedFile = $state<File | null>(null);
	let dragActive = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);

	let title = $state('');
	let version = $state('v1.0');
	let accessLevel = $state<AccessLevel>('all_staff');
	let divisionId = $state('');
	let status = $state<DocumentStatus>('draft');

	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});

	$effect(() => {
		if (open) {
			selectedFile = null;
			dragActive = false;
			title = '';
			version = 'v1.0';
			accessLevel = 'all_staff';
			divisionId = divisions[0]?.id ?? '';
			status = 'draft';
			formError = '';
			fieldErrors = {};
			if (fileInputEl) {
				fileInputEl.value = '';
			}
		}
	});

	function handleSelectedFile(file: File | null): void {
		selectedFile = file;
		if (fieldErrors.file) {
			const next = { ...fieldErrors };
			delete next.file;
			fieldErrors = next;
		}
		if (!file) {
			return;
		}

		const fileErr = validateSopFile(file);
		if (fileErr) {
			fieldErrors = { ...fieldErrors, file: fileErr };
			return;
		}

		if (!title.trim()) {
			title = suggestTitleFromFileName(file.name);
		}
	}

	function handleFileInputChange(event: Event): void {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0] ?? null;
		handleSelectedFile(file);
	}

	function handleDrop(event: DragEvent): void {
		event.preventDefault();
		dragActive = false;
		const file = event.dataTransfer?.files?.[0] ?? null;
		if (file) {
			handleSelectedFile(file);
		}
	}

	function clearFile(): void {
		selectedFile = null;
		if (fileInputEl) {
			fileInputEl.value = '';
		}
	}

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const cleanTitle = title.trim();
		const cleanVersion = version.trim();
		const localErrors: FieldErrors = {};

		const fileErr = validateSopFile(selectedFile);
		if (fileErr) {
			localErrors.file = fileErr;
		}

		if (!cleanTitle) {
			localErrors.title = 'Document title is required.';
		} else if (cleanTitle.length > 255) {
			localErrors.title = 'Document title must be 255 characters or fewer.';
		}

		if (!cleanVersion) {
			localErrors.version = 'Version is required (for example v1.0).';
		} else if (cleanVersion.length > 50) {
			localErrors.version = 'Version must be 50 characters or fewer.';
		}

		if (accessLevel === 'division_only' && !divisionId) {
			localErrors.division_id = 'Select a target division for division-restricted SOPs.';
		}

		if (Object.keys(localErrors).length > 0 || !selectedFile) {
			fieldErrors = localErrors;
			return;
		}

		submitting = true;
		try {
			const uploaded = await uploadDocumentApi({
				file: selectedFile,
				title: cleanTitle,
				version: cleanVersion,
				access_level: accessLevel,
				division_id: accessLevel === 'division_only' ? divisionId : undefined,
				status
			});
			toast.success(`Uploaded "${uploaded.title}". Indexing has started.`);
			onUploaded(uploaded);
			onClose();
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
				} else if (err.code === 'PAYLOAD_TOO_LARGE') {
					fieldErrors = {
						file: `File exceeds the ${MAX_UPLOAD_MEGABYTES} MB server upload limit.`
					};
					formError = err.message;
				} else {
					formError = err.message;
				}
			} else {
				formError = 'Network error while uploading SOP document.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<Modal
	{open}
	title="Upload SOP Document"
	description="Upload an official SOP file to store in object storage and index for Copilot retrieval."
	busy={submitting}
	maxWidthClass="max-w-xl"
	{onClose}
>
	{#if formError}
		<div
			role="alert"
			class="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
		>
			{formError}
		</div>
	{/if}

	<form onsubmit={handleSubmit} novalidate class="space-y-4">
		<div>
			<span class="block text-sm font-medium text-ink-primary">Document File</span>
			<input
				bind:this={fileInputEl}
				id="sop-file-upload"
				type="file"
				accept=".pdf,.docx,.txt,.md"
				onchange={handleFileInputChange}
				class="sr-only"
			/>

			{#if selectedFile}
				<div
					class="mt-1.5 flex items-center justify-between gap-3 rounded-xl border border-emerald-brand/30 bg-emerald-tint/60 px-4 py-3"
				>
					<div class="flex min-w-0 items-center gap-3">
						<span
							class="rounded-lg border border-emerald-brand/25 bg-white px-2 py-1 font-mono text-xs font-semibold text-emerald-ink uppercase"
						>
							{extractFileExtension(selectedFile.name) || 'FILE'}
						</span>
						<div class="min-w-0">
							<p class="truncate text-sm font-semibold text-ink-primary">{selectedFile.name}</p>
							<p class="text-xs text-ink-secondary tabular-nums">
								{formatFileSize(selectedFile.size)}
							</p>
						</div>
					</div>
					<button
						type="button"
						disabled={submitting}
						onclick={clearFile}
						class="shrink-0 rounded-lg border border-cream-border-strong bg-white px-2.5 py-1 text-xs font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-surface"
					>
						Replace
					</button>
				</div>
			{:else}
				<label
					for="sop-file-upload"
					ondragover={(e) => {
						e.preventDefault();
						dragActive = true;
					}}
					ondragleave={() => (dragActive = false)}
					ondrop={handleDrop}
					class="mt-1.5 flex cursor-pointer flex-col items-center justify-center rounded-xl border border-dashed px-5 py-7 text-center transition-colors duration-150 {dragActive
						? 'border-emerald-brand bg-emerald-tint/50'
						: 'border-cream-border-strong bg-white hover:bg-cream-surface/50'}"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="h-7 w-7 text-emerald-brand"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5m-13.5-9L12 3m0 0 4.5 4.5M12 3v13.5"
						/>
					</svg>
					<span class="mt-2 text-sm font-semibold text-ink-primary">
						Drop your SOP file here, or <span class="text-emerald-brand underline">browse</span>
					</span>
					<span class="mt-1 text-xs text-ink-muted">
						Accepted formats: PDF (searchable text), DOCX, TXT, MD • Up to {MAX_UPLOAD_MEGABYTES} MB
					</span>
				</label>
			{/if}

			{#if fieldErrors.file}
				<p class="mt-1.5 text-xs font-medium text-rose-700">{fieldErrors.file}</p>
			{/if}
		</div>

		<div class="grid gap-4 sm:grid-cols-3">
			<div class="sm:col-span-2">
				<label for="upload-doc-title" class="block text-sm font-medium text-ink-primary">
					Document Title
				</label>
				<input
					id="upload-doc-title"
					type="text"
					maxlength="255"
					placeholder="Patient Refund & Cancellation SOP"
					bind:value={title}
					aria-invalid={Boolean(fieldErrors.title)}
					class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
				/>
				{#if fieldErrors.title}
					<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.title}</p>
				{/if}
			</div>

			<div>
				<label for="upload-doc-version" class="block text-sm font-medium text-ink-primary">
					Version
				</label>
				<input
					id="upload-doc-version"
					type="text"
					maxlength="50"
					placeholder="v1.0"
					bind:value={version}
					aria-invalid={Boolean(fieldErrors.version)}
					class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 font-mono text-sm text-ink-primary placeholder:font-sans placeholder:text-ink-muted focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
				/>
				{#if fieldErrors.version}
					<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.version}</p>
				{/if}
			</div>
		</div>

		<div class="grid gap-4 sm:grid-cols-2">
			<div>
				<label for="upload-doc-access" class="block text-sm font-medium text-ink-primary">
					Access Level
				</label>
				<select
					id="upload-doc-access"
					bind:value={accessLevel}
					onchange={() => {
						if (accessLevel === 'division_only' && !divisionId && divisions[0]) {
							divisionId = divisions[0].id;
						}
					}}
					class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
				>
					<option value="all_staff">All Staff — Company-wide</option>
					<option value="division_only">Division Only — Scoped department</option>
					<option value="manager_only">Admin Only — Restricted leadership</option>
				</select>
				{#if fieldErrors.access_level}
					<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.access_level}</p>
				{/if}
			</div>

			<div>
				<label for="upload-doc-status" class="block text-sm font-medium text-ink-primary">
					Publication Status
				</label>
				<select
					id="upload-doc-status"
					bind:value={status}
					class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
				>
					<option value="draft">Draft — Hidden from Copilot</option>
					<option value="published">Published — Live once indexed</option>
				</select>
				{#if fieldErrors.status}
					<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.status}</p>
				{/if}
			</div>
		</div>

		{#if accessLevel === 'division_only'}
			<div>
				<label for="upload-doc-division" class="block text-sm font-medium text-ink-primary">
					Target Division
				</label>
				{#if divisions.length === 0}
					<p
						class="mt-1.5 rounded-xl border border-gold-border bg-gold-tint px-3.5 py-2.5 text-xs leading-relaxed text-gold-ink"
					>
						No divisions exist in this workspace yet. Create a division in
						<strong>Team & Divisions</strong> first, or choose <strong>All Staff</strong>.
					</p>
				{:else}
					<select
						id="upload-doc-division"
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
					<span>Uploading & indexing...</span>
				{:else}
					<span>Upload SOP</span>
				{/if}
			</button>
		</div>
	</form>
</Modal>
