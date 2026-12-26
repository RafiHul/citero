<script lang="ts">
	import {
		ApiError,
		listDivisionsApi,
		listDocumentsApi,
		updateDocumentApi
	} from '#lib/api/index.js';
	import DeleteDocumentModal from '#lib/components/documents/DeleteDocumentModal.svelte';
	import EditDocumentModal from '#lib/components/documents/EditDocumentModal.svelte';
	import UploadDocumentModal from '#lib/components/documents/UploadDocumentModal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { toast } from '#lib/state/toast.svelte.js';
	import type {
		AccessLevel,
		DivisionItem,
		DocumentItem,
		DocumentStatus
	} from '#lib/types/index.js';
	import { formatSessionTimestamp } from '#lib/utils/date.js';
	import { accessLevelBadgeVariant, formatAccessLevelLabel } from '#lib/utils/documents.js';

	const PAGE_LIMIT = 20;
	const POLL_INTERVAL_MS = 3000;

	let divisions = $state<DivisionItem[]>([]);
	let documents = $state<DocumentItem[]>([]);
	let loading = $state(true);
	let loadError = $state<string | null>(null);

	let filterStatus = $state<DocumentStatus | ''>('');
	let filterAccessLevel = $state<AccessLevel | ''>('');
	let filterDivisionId = $state('');

	let currentPage = $state(1);
	let totalDocuments = $state(0);
	let togglingDocId = $state<string | null>(null);

	let uploadModalOpen = $state(false);
	let editingDoc = $state<DocumentItem | null>(null);
	let deletingDoc = $state<DocumentItem | null>(null);

	let didInitLoad = false;
	let pollInFlight = false;

	const hasActiveFilters = $derived(Boolean(filterStatus || filterAccessLevel || filterDivisionId));
	const hasProcessingDocs = $derived(documents.some((doc) => doc.indexing_status === 'processing'));
	const totalPages = $derived(Math.max(1, Math.ceil(totalDocuments / PAGE_LIMIT)));
	const rangeStart = $derived(totalDocuments === 0 ? 0 : (currentPage - 1) * PAGE_LIMIT + 1);
	const rangeEnd = $derived(Math.min(currentPage * PAGE_LIMIT, totalDocuments));

	$effect(() => {
		if (!didInitLoad) {
			didInitLoad = true;
			void loadInitial();
		}
	});

	$effect(() => {
		if (loading || !hasProcessingDocs) {
			return;
		}

		const pageSnapshot = currentPage;
		const statusSnapshot = filterStatus;
		const accessSnapshot = filterAccessLevel;
		const divisionSnapshot = filterDivisionId;

		const timer = window.setInterval(() => {
			if (pollInFlight) {
				return;
			}
			pollInFlight = true;
			void listDocumentsApi({
				page: pageSnapshot,
				limit: PAGE_LIMIT,
				status: statusSnapshot,
				access_level: accessSnapshot,
				division_id: divisionSnapshot || undefined
			})
				.then((res) => {
					documents = res.documents;
					totalDocuments = res.meta.total;
				})
				.catch(() => {})
				.finally(() => {
					pollInFlight = false;
				});
		}, POLL_INTERVAL_MS);

		return () => {
			window.clearInterval(timer);
		};
	});

	async function loadInitial(): Promise<void> {
		loading = true;
		loadError = null;
		try {
			const [divList, docsRes] = await Promise.all([
				listDivisionsApi(),
				listDocumentsApi({ page: 1, limit: PAGE_LIMIT })
			]);
			divisions = [...divList].sort((a, b) => a.name.localeCompare(b.name));
			documents = docsRes.documents;
			currentPage = docsRes.meta.page;
			totalDocuments = docsRes.meta.total;
		} catch (err) {
			if (err instanceof ApiError) {
				loadError = err.message;
			} else {
				loadError = 'Unable to load SOP documents.';
			}
		} finally {
			loading = false;
		}
	}

	async function fetchDocuments(targetPage: number): Promise<void> {
		loading = true;
		loadError = null;
		try {
			const res = await listDocumentsApi({
				page: targetPage,
				limit: PAGE_LIMIT,
				status: filterStatus,
				access_level: filterAccessLevel,
				division_id: filterDivisionId || undefined
			});
			documents = res.documents;
			currentPage = res.meta.page;
			totalDocuments = res.meta.total;
		} catch (err) {
			if (err instanceof ApiError) {
				loadError = err.message;
			} else {
				loadError = 'Unable to load SOP documents.';
			}
		} finally {
			loading = false;
		}
	}

	function applyFilters(): void {
		void fetchDocuments(1);
	}

	function resetFilters(): void {
		filterStatus = '';
		filterAccessLevel = '';
		filterDivisionId = '';
		void fetchDocuments(1);
	}

	function handleUploaded(): void {
		filterStatus = '';
		filterAccessLevel = '';
		filterDivisionId = '';
		void fetchDocuments(1);
	}

	function handleUpdated(updated: DocumentItem): void {
		documents = documents.map((doc) => (doc.id === updated.id ? updated : doc));
	}

	function handleDeleted(deletedId: string): void {
		const remaining = documents.filter((doc) => doc.id !== deletedId);
		totalDocuments = Math.max(0, totalDocuments - 1);
		if (remaining.length === 0 && currentPage > 1) {
			void fetchDocuments(currentPage - 1);
		} else {
			documents = remaining;
		}
	}

	async function handleQuickStatusToggle(doc: DocumentItem): Promise<void> {
		if (togglingDocId) {
			return;
		}

		const nextStatus: DocumentStatus = doc.status === 'published' ? 'draft' : 'published';
		togglingDocId = doc.id;
		try {
			const updated = await updateDocumentApi(doc.id, { status: nextStatus });
			if (filterStatus && filterStatus !== updated.status) {
				void fetchDocuments(currentPage);
			} else {
				handleUpdated(updated);
			}
			toast.success(
				updated.status === 'published'
					? `"${updated.title}" is now Published.`
					: `"${updated.title}" moved to Draft.`
			);
		} catch (err) {
			if (err instanceof ApiError) {
				toast.error(err.message);
			} else {
				toast.error('Unable to update publication status.');
			}
		} finally {
			togglingDocId = null;
		}
	}
</script>

<svelte:head>
	<title>SOP Documents — Citero Admin</title>
</svelte:head>

<div class="mx-auto w-full max-w-6xl px-6 py-8 lg:px-10 lg:py-10">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="max-w-xl">
			<div class="flex flex-wrap items-center gap-2.5">
				<h1 class="text-2xl font-semibold tracking-tight text-ink-primary">
					SOP Document Management
				</h1>
				{#if !loading}
					<span
						class="rounded-full border border-cream-border bg-cream-surface px-2.5 py-0.5 text-xs font-medium text-ink-secondary tabular-nums"
					>
						{totalDocuments}
					</span>
				{/if}
			</div>
			<p class="mt-1.5 text-sm leading-relaxed text-ink-secondary">
				Upload official SOP files, monitor vector indexing progress, and control publication and
				division visibility.
			</p>
		</div>

		<div class="flex items-center gap-3">
			{#if hasProcessingDocs}
				<span
					class="inline-flex items-center gap-2 rounded-full border border-gold-border bg-gold-tint px-3 py-1 text-xs font-medium text-gold-ink"
				>
					<Spinner size="sm" />
					<span>Indexing in progress</span>
				</span>
			{/if}

			<button
				type="button"
				onclick={() => (uploadModalOpen = true)}
				class="inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2.5 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover"
			>
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.75"
					class="h-4 w-4"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5m-13.5-9L12 3m0 0 4.5 4.5M12 3v13.5"
					/>
				</svg>
				<span>Upload SOP</span>
			</button>
		</div>
	</header>

	<div class="mt-6 rounded-2xl border border-cream-border bg-white p-4">
		<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
			<div>
				<label for="filter-status" class="block text-xs font-medium text-ink-secondary">
					Publication Status
				</label>
				<select
					id="filter-status"
					bind:value={filterStatus}
					onchange={applyFilters}
					class="mt-1 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3 py-2 text-sm text-ink-primary focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
				>
					<option value="">All statuses</option>
					<option value="published">Published</option>
					<option value="draft">Draft</option>
				</select>
			</div>

			<div>
				<label for="filter-access" class="block text-xs font-medium text-ink-secondary">
					Access Level
				</label>
				<select
					id="filter-access"
					bind:value={filterAccessLevel}
					onchange={applyFilters}
					class="mt-1 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3 py-2 text-sm text-ink-primary focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
				>
					<option value="">All access levels</option>
					<option value="all_staff">All Staff</option>
					<option value="division_only">Division Only</option>
					<option value="manager_only">Admin Only</option>
				</select>
			</div>

			<div>
				<label for="filter-division" class="block text-xs font-medium text-ink-secondary">
					Division
				</label>
				<select
					id="filter-division"
					bind:value={filterDivisionId}
					onchange={applyFilters}
					class="mt-1 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3 py-2 text-sm text-ink-primary focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
				>
					<option value="">All divisions</option>
					{#each divisions as division (division.id)}
						<option value={division.id}>{division.name}</option>
					{/each}
				</select>
			</div>

			<div class="flex items-end">
				{#if hasActiveFilters}
					<button
						type="button"
						onclick={resetFilters}
						class="w-full rounded-xl border border-cream-border-strong bg-cream-surface px-3.5 py-2 text-sm font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-border/60"
					>
						Reset filters
					</button>
				{/if}
			</div>
		</div>
	</div>

	{#if loading}
		<div
			aria-label="Loading SOP documents"
			class="mt-5 divide-y divide-cream-border rounded-2xl border border-cream-border bg-white"
		>
			<div class="h-11 bg-cream-surface/75"></div>
			{#each [1, 2, 3, 4] as row (row)}
				<div class="flex items-center justify-between gap-4 px-5 py-4">
					<div class="space-y-2">
						<div class="h-4 w-56 animate-pulse rounded bg-cream-border"></div>
						<div class="h-3 w-40 animate-pulse rounded bg-cream-surface"></div>
					</div>
					<div class="flex items-center gap-3">
						<div class="h-6 w-20 animate-pulse rounded-full bg-cream-surface"></div>
						<div class="h-6 w-20 animate-pulse rounded-full bg-cream-surface"></div>
					</div>
				</div>
			{/each}
		</div>
	{:else if loadError}
		<div
			role="alert"
			class="mt-5 rounded-2xl border border-rose-200 bg-rose-50 p-6 text-sm text-rose-900"
		>
			<p class="font-semibold">Failed to load SOP documents</p>
			<p class="mt-1 text-rose-800">{loadError}</p>
			<button
				type="button"
				onclick={() => void fetchDocuments(currentPage)}
				class="mt-4 inline-flex items-center gap-2 rounded-xl border border-rose-300 bg-white px-4 py-2 text-xs font-semibold text-rose-900 transition-colors duration-150 hover:bg-rose-100/50"
			>
				Try again
			</button>
		</div>
	{:else if documents.length === 0}
		<div class="mt-5">
			{#if hasActiveFilters}
				<EmptyState
					title="No documents match your active filters"
					description="Try clearing one or more filters to view all SOP documents in this workspace."
				>
					{#snippet action()}
						<button
							type="button"
							onclick={resetFilters}
							class="rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2 text-sm font-semibold text-ink-primary hover:bg-cream-border/60"
						>
							Clear filters
						</button>
					{/snippet}
				</EmptyState>
			{:else}
				<EmptyState
					title="No SOP documents uploaded yet"
					description="Upload your first PDF, DOCX, TXT, or Markdown SOP so Copilot can answer team questions with verifiable citations."
				>
					{#snippet action()}
						<button
							type="button"
							onclick={() => (uploadModalOpen = true)}
							class="inline-flex items-center gap-2 rounded-xl bg-emerald-brand px-4 py-2 text-sm font-semibold text-cream-canvas hover:bg-emerald-brand-hover"
						>
							Upload First SOP
						</button>
					{/snippet}
				</EmptyState>
			{/if}
		</div>
	{:else}
		<div class="mt-5 overflow-hidden rounded-2xl border border-cream-border bg-white">
			<div class="overflow-x-auto">
				<table class="min-w-full divide-y divide-cream-border text-left text-sm">
					<thead class="bg-cream-surface/75 text-xs font-semibold text-ink-secondary">
						<tr>
							<th scope="col" class="px-5 py-3.5">Document</th>
							<th scope="col" class="px-4 py-3.5">Version</th>
							<th scope="col" class="px-4 py-3.5">Access Scope</th>
							<th scope="col" class="px-4 py-3.5">Indexing</th>
							<th scope="col" class="px-4 py-3.5">Status</th>
							<th scope="col" class="px-5 py-3.5 text-right">Actions</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-cream-border">
						{#each documents as doc (doc.id)}
							<tr class="transition-colors duration-150 hover:bg-cream-canvas/55">
								<td class="max-w-xs px-5 py-4 align-top">
									<p class="font-semibold text-ink-primary">{doc.title}</p>
									<div class="mt-1 flex flex-wrap items-center gap-1.5 text-xs text-ink-muted">
										<span
											class="rounded border border-cream-border bg-cream-surface px-1.5 py-0.5 font-mono text-[11px] font-semibold text-ink-secondary uppercase"
										>
											{doc.file_type}
										</span>
										<span class="truncate">{doc.file_name}</span>
										<span>•</span>
										<span class="tabular-nums">{formatSessionTimestamp(doc.updated_at)}</span>
									</div>
								</td>

								<td class="px-4 py-4 align-top whitespace-nowrap">
									<span
										class="rounded-md border border-cream-border bg-cream-surface px-2 py-0.5 font-mono text-xs font-medium text-ink-primary"
									>
										{doc.version}
									</span>
								</td>

								<td class="px-4 py-4 align-top">
									<div class="flex flex-col items-start gap-1">
										<Badge variant={accessLevelBadgeVariant(doc.access_level)}>
											{formatAccessLevelLabel(doc.access_level)}
										</Badge>
										{#if doc.division}
											<span class="text-xs font-medium text-ink-secondary">
												{doc.division.name}
											</span>
										{/if}
									</div>
								</td>

								<td class="max-w-xs px-4 py-4 align-top">
									{#if doc.indexing_status === 'ready'}
										<Badge variant="success">Ready</Badge>
									{:else if doc.indexing_status === 'processing'}
										<Badge variant="warning">
											<Spinner size="sm" />
											<span>Processing</span>
										</Badge>
									{:else}
										<div class="space-y-1.5">
											<Badge variant="danger">Failed</Badge>
											{#if doc.indexing_error}
												<p class="text-xs leading-relaxed text-rose-800">
													{doc.indexing_error}
												</p>
											{/if}
										</div>
									{/if}
								</td>

								<td class="px-4 py-4 align-top whitespace-nowrap">
									<button
										type="button"
										disabled={togglingDocId === doc.id}
										onclick={() => void handleQuickStatusToggle(doc)}
										title={doc.status === 'published'
											? 'Click to move to Draft'
											: 'Click to Publish'}
										class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold transition-colors duration-150 disabled:opacity-50 {doc.status ===
										'published'
											? 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink hover:bg-emerald-brand/15'
											: 'border-cream-border-strong bg-cream-surface text-ink-secondary hover:bg-cream-border/60 hover:text-ink-primary'}"
									>
										<span
											class="h-1.5 w-1.5 rounded-full {doc.status === 'published'
												? 'bg-emerald-brand'
												: 'bg-ink-muted'}"
										></span>
										<span>{doc.status === 'published' ? 'Published' : 'Draft'}</span>
									</button>
								</td>

								<td class="px-5 py-4 text-right align-top whitespace-nowrap">
									<div class="inline-flex items-center gap-1.5">
										<button
											type="button"
											onclick={() => (editingDoc = doc)}
											class="rounded-lg border border-cream-border-strong/80 bg-cream-canvas px-3 py-1.5 text-xs font-semibold text-ink-primary transition-colors duration-150 hover:bg-cream-surface"
										>
											Edit
										</button>
										<button
											type="button"
											onclick={() => (deletingDoc = doc)}
											class="rounded-lg border border-rose-200 bg-rose-50 px-3 py-1.5 text-xs font-semibold text-rose-800 transition-colors duration-150 hover:bg-rose-100"
										>
											Delete
										</button>
									</div>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			{#if totalPages > 1}
				<div
					class="flex flex-wrap items-center justify-between gap-3 border-t border-cream-border bg-cream-surface/40 px-5 py-3 text-xs text-ink-secondary"
				>
					<span class="tabular-nums">
						Showing {rangeStart}–{rangeEnd} of {totalDocuments} documents
					</span>
					<div class="flex items-center gap-2">
						<button
							type="button"
							disabled={currentPage <= 1 || loading}
							onclick={() => void fetchDocuments(currentPage - 1)}
							class="rounded-lg border border-cream-border-strong bg-white px-3 py-1.5 font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-surface disabled:cursor-not-allowed disabled:opacity-45"
						>
							Previous
						</button>
						<span class="px-1 font-medium text-ink-primary tabular-nums">
							Page {currentPage} of {totalPages}
						</span>
						<button
							type="button"
							disabled={currentPage >= totalPages || loading}
							onclick={() => void fetchDocuments(currentPage + 1)}
							class="rounded-lg border border-cream-border-strong bg-white px-3 py-1.5 font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-surface disabled:cursor-not-allowed disabled:opacity-45"
						>
							Next
						</button>
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>

<UploadDocumentModal
	open={uploadModalOpen}
	{divisions}
	onClose={() => (uploadModalOpen = false)}
	onUploaded={handleUploaded}
/>

<EditDocumentModal
	document={editingDoc}
	{divisions}
	onClose={() => (editingDoc = null)}
	onUpdated={handleUpdated}
/>

<DeleteDocumentModal
	document={deletingDoc}
	onClose={() => (deletingDoc = null)}
	onDeleted={handleDeleted}
/>
