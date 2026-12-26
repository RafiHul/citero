<script lang="ts">
	import AppSidebar from './AppSidebar.svelte';

	interface Props {
		open: boolean;
		onClose: () => void;
	}

	let { open, onClose }: Props = $props();

	let dialogEl = $state<HTMLDialogElement | null>(null);

	$effect(() => {
		if (!dialogEl) {
			return;
		}
		if (open && !dialogEl.open) {
			dialogEl.showModal();
		} else if (!open && dialogEl.open) {
			dialogEl.close();
		}
	});

	function handleCancel(event: Event): void {
		event.preventDefault();
		onClose();
	}

	function handleBackdropClick(event: MouseEvent): void {
		if (event.target === dialogEl) {
			onClose();
		}
	}
</script>

<dialog
	bind:this={dialogEl}
	aria-label="Workspace navigation"
	oncancel={handleCancel}
	onclick={handleBackdropClick}
	class="m-0 mr-auto h-dvh max-h-dvh w-80 max-w-[calc(100vw-3rem)] bg-cream-surface p-0 text-ink-primary shadow-[12px_0_36px_-10px_rgb(24_34_30/0.22)] lg:hidden"
>
	<AppSidebar onNavigate={onClose} {onClose} />
</dialog>
