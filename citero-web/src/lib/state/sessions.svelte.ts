import { ApiError, listChatSessionsApi } from '#lib/api/index.js';
import type { SessionSummary } from '#lib/types/index.js';

const PAGE_LIMIT = 20;

class ChatSessionsState {
	sessions = $state<SessionSummary[]>([]);
	activeSessionId = $state<string | null>(null);
	newChatNonce = $state(0);
	loading = $state(false);
	loadingMore = $state(false);
	error = $state<string | null>(null);
	page = $state(1);
	totalPages = $state(1);
	totalItems = $state(0);

	private loadedForUserId: string | null = null;
	private inflightLoad: Promise<void> | null = null;

	readonly hasMore = $derived(this.page < this.totalPages);
	readonly activeSession = $derived(
		this.sessions.find((item) => item.id === this.activeSessionId) ?? null
	);

	async loadInitial(userId: string, force = false): Promise<void> {
		if (!userId) {
			return;
		}
		if (!force && this.loadedForUserId === userId && !this.error) {
			return;
		}
		if (this.inflightLoad && !force) {
			return this.inflightLoad;
		}

		if (this.loadedForUserId !== userId) {
			this.sessions = [];
			this.activeSessionId = null;
			this.page = 1;
			this.totalPages = 1;
			this.totalItems = 0;
		}

		this.inflightLoad = this.fetchFirstPage(userId);
		try {
			await this.inflightLoad;
		} finally {
			this.inflightLoad = null;
		}
	}

	private async fetchFirstPage(userId: string): Promise<void> {
		this.loading = true;
		this.error = null;
		try {
			const res = await listChatSessionsApi(1, PAGE_LIMIT);
			this.sessions = res.sessions;
			this.page = res.meta.page;
			this.totalItems = res.meta.total;
			this.totalPages = Math.max(1, Math.ceil(res.meta.total / Math.max(1, res.meta.limit)));
			this.loadedForUserId = userId;
		} catch (err) {
			if (err instanceof ApiError) {
				this.error = err.message;
			} else {
				this.error = 'Unable to load chat history.';
			}
		} finally {
			this.loading = false;
		}
	}

	async loadMore(): Promise<void> {
		if (this.loading || this.loadingMore || !this.hasMore) {
			return;
		}

		this.loadingMore = true;
		this.error = null;
		try {
			const nextPage = this.page + 1;
			const res = await listChatSessionsApi(nextPage, PAGE_LIMIT);
			const existingIds = new Set(this.sessions.map((item) => item.id));
			const appended = res.sessions.filter((item) => !existingIds.has(item.id));
			this.sessions = [...this.sessions, ...appended];
			this.page = res.meta.page;
			this.totalItems = res.meta.total;
			this.totalPages = Math.max(1, Math.ceil(res.meta.total / Math.max(1, res.meta.limit)));
		} catch (err) {
			if (err instanceof ApiError) {
				this.error = err.message;
			} else {
				this.error = 'Unable to load older conversations.';
			}
		} finally {
			this.loadingMore = false;
		}
	}

	selectSession(sessionId: string): void {
		this.activeSessionId = sessionId;
	}

	startNewChat(): void {
		this.activeSessionId = null;
		this.newChatNonce += 1;
	}

	upsertSession(summary: SessionSummary): void {
		const filtered = this.sessions.filter((item) => item.id !== summary.id);
		const existed = filtered.length !== this.sessions.length;
		this.sessions = [summary, ...filtered];
		if (!existed) {
			this.totalItems += 1;
		}
		this.activeSessionId = summary.id;
	}

	reset(): void {
		this.sessions = [];
		this.activeSessionId = null;
		this.newChatNonce = 0;
		this.loading = false;
		this.loadingMore = false;
		this.error = null;
		this.page = 1;
		this.totalPages = 1;
		this.totalItems = 0;
		this.loadedForUserId = null;
		this.inflightLoad = null;
	}
}

export const sessionsState = new ChatSessionsState();
