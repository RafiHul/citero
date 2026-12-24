export type ToastVariant = 'success' | 'error' | 'info';

export interface ToastItem {
	id: number;
	variant: ToastVariant;
	message: string;
}

class ToastManager {
	items = $state<ToastItem[]>([]);
	private nextId = 1;

	push(variant: ToastVariant, message: string, durationMs = 4200): number {
		const id = this.nextId++;
		this.items.push({ id, variant, message });
		if (durationMs > 0 && typeof window !== 'undefined') {
			window.setTimeout(() => {
				this.dismiss(id);
			}, durationMs);
		}
		return id;
	}

	success(message: string, durationMs?: number): number {
		return this.push('success', message, durationMs);
	}

	error(message: string, durationMs = 5500): number {
		return this.push('error', message, durationMs);
	}

	info(message: string, durationMs?: number): number {
		return this.push('info', message, durationMs);
	}

	dismiss(id: number): void {
		this.items = this.items.filter((item) => item.id !== id);
	}
}

export const toast = new ToastManager();
