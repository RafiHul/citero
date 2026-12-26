<script lang="ts">
	import { ApiError, deleteDocumentApi } from '#lib/api/index.js';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { DocumentItem } from '#lib/types/index.js';

	interface Props {
		document: DocumentItem | null;
		onClose: () => void;
		onDeleted: (documentId: string) => void;
	}

	let { document, onClose, onDeleted }: Props = $props();

	let deleting = $state(false);
	let errorMsg = $state('');

	$effect(() => {
		if (document) {
			errorMsg = '';
		}
	});

	async function handleConfirmDelete(): Promise<void> {
		if (!document || deleting) {
			return;
		}

		deleting = true;
		errorMsg = '';
		try {
			await deleteDocumentApi(document.id);
			toast.success(`Deleted "${document.title}".`);
			onDeleted(document.id);
			onClose();
		} catch (err) {
			if (err instanceof ApiError) {
				errorMsg = err.message;
			} else {
				errorMsg = 'Network error while deleting SOP document.';
			}
		} finally {
			deleting = false;
		}
	}
</script>

<Modal
	open={Boolean(document)}
	title="Delete SOP Document"
	busy={deleting}
	maxWidthClass="max-w-md"
	{onClose}
>
	{#if document}
		{#if errorMsg}
			<div
				role="alert"
				class="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
			>
				{errorMsg}
			</div>
		{/if}

		<p class="text-sm leading-relaxed text-ink-secondary">
			Are you sure you want to permanently delete
			<strong class="font-semibold text-ink-primary">{document.title}</strong>
			(<span class="font-mono text-xs text-ink-primary">{document.version}</span>)?
		</p>
		<p
			class="mt-3 rounded-xl border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-xs leading-relaxed text-rose-900"
		>
			This action removes the file from object storage and deletes all indexed vector chunks.
			Copilot will no longer cite this document.
		</p>

		<div class="mt-5 flex items-center justify-end gap-2.5 border-t border-cream-border pt-4">
			<button
				type="button"
				disabled={deleting}
				onclick={onClose}
				class="rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2 text-sm font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-border/60 disabled:opacity-50"
			>
				Cancel
			</button>
			<button
				type="button"
				disabled={deleting}
				onclick={() => void handleConfirmDelete()}
				class="inline-flex items-center justify-center gap-2 rounded-xl bg-rose-700 px-4 py-2 text-sm font-semibold text-white transition-colors duration-150 hover:bg-rose-800 disabled:cursor-not-allowed disabled:opacity-55"
			>
				{#if deleting}
					<Spinner size="sm" />
					<span>Deleting...</span>
				{:else}
					<span>Delete Document</span>
				{/if}
			</button>
		</div>
	{/if}
</Modal>
