<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { sessionsState } from '#lib/state/sessions.svelte.js';
	import { formatSessionTimestamp } from '#lib/utils/date.js';

	interface Props {
		onNavigate?: () => void;
		onClose?: () => void;
	}

	let { onNavigate, onClose }: Props = $props();

	const pathname = $derived(page.url.pathname);
	const isCopilotRoute = $derived(pathname === '/copilot');
	const isDocumentsRoute = $derived(pathname.startsWith('/admin/documents'));
	const isTeamRoute = $derived(pathname.startsWith('/admin/team'));
	const isSettingsRoute = $derived(pathname.startsWith('/admin/settings'));

	const userInitials = $derived.by(() => {
		const raw = authState.user?.name?.trim() ?? '';
		if (!raw) {
			return 'CT';
		}
		const parts = raw.split(/\s+/).filter(Boolean);
		if (parts.length === 1) {
			return parts[0].slice(0, 2).toUpperCase();
		}
		return `${parts[0][0] ?? ''}${parts[parts.length - 1][0] ?? ''}`.toUpperCase();
	});

	function isSessionSelected(sessionId: string): boolean {
		return isCopilotRoute && sessionsState.activeSessionId === sessionId;
	}

	async function handleNewChat(): Promise<void> {
		sessionsState.startNewChat();
		onNavigate?.();
		if (!isCopilotRoute) {
			await goto(resolve('/(app)/copilot'));
		}
	}

	async function handleSelectSession(sessionId: string): Promise<void> {
		sessionsState.selectSession(sessionId);
		onNavigate?.();
		if (!isCopilotRoute) {
			await goto(resolve('/(app)/copilot'));
		}
	}

	function handleRetrySessions(): void {
		const userId = authState.user?.id;
		if (userId) {
			void sessionsState.loadInitial(userId, true);
		}
	}

	async function handleSignOut(): Promise<void> {
		onNavigate?.();
		await authState.logout();
	}
</script>

<div class="flex h-full flex-col bg-cream-surface text-ink-primary">
	<div class="border-b border-cream-border px-4 pt-5 pb-4">
		<div class="flex items-center gap-3 px-1">
			<div
				class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-emerald-brand text-cream-canvas"
			>
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.75"
					class="h-5 w-5"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="M12 6.042A8.967 8.967 0 0 0 6 3.75c-1.052 0-2.062.18-3 .512v14.25A8.987 8.987 0 0 1 6 18c2.305 0 4.408.867 6 2.292m0-14.25a8.966 8.966 0 0 1 6-2.292c1.052 0 2.062.18 3 .512v14.25A8.987 8.987 0 0 0 18 18a8.967 8.967 0 0 0-6 2.292m0-14.25v14.25"
					/>
				</svg>
			</div>
			<div class="min-w-0 flex-1">
				<div class="flex items-center gap-2">
					<span class="text-sm font-semibold tracking-tight text-ink-primary">Citero</span>
					<span
						class="truncate rounded-md border border-cream-border-strong/70 bg-cream-canvas px-1.5 py-0.5 text-[11px] font-medium text-ink-secondary"
					>
						{authState.organization?.slug ?? 'workspace'}
					</span>
				</div>
				<p class="truncate text-xs font-medium text-ink-secondary">
					{authState.organization?.name ?? 'Organization Workspace'}
				</p>
			</div>
			{#if onClose}
				<button
					type="button"
					onclick={onClose}
					aria-label="Close navigation menu"
					class="shrink-0 rounded-lg p-1.5 text-ink-muted transition-colors duration-150 hover:bg-cream-canvas hover:text-ink-primary"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="h-5 w-5"
					>
						<path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" />
					</svg>
				</button>
			{/if}
		</div>

		<button
			type="button"
			onclick={() => void handleNewChat()}
			class="mt-4 inline-flex w-full items-center justify-center gap-2 rounded-xl bg-emerald-brand px-3.5 py-2.5 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover"
		>
			<svg
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="1.75"
				class="h-4 w-4"
			>
				<path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15" />
			</svg>
			<span>New Chat</span>
		</button>
	</div>

	<div class="flex-1 space-y-6 overflow-y-auto px-3 py-4">
		{#if authState.isAdmin}
			<nav aria-label="Workspace administration" class="space-y-1">
				<div class="px-2.5 pb-1 text-xs font-semibold text-ink-secondary">Administration</div>

				<a
					href={resolve('/(app)/copilot')}
					onclick={() => onNavigate?.()}
					aria-current={isCopilotRoute ? 'page' : undefined}
					class="flex items-center gap-2.5 rounded-xl border px-3 py-2 text-sm font-medium transition-colors duration-150 {isCopilotRoute
						? 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink'
						: 'border-transparent text-ink-primary hover:bg-cream-canvas/80'}"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="h-4 w-4 shrink-0 {isCopilotRoute ? 'text-emerald-brand' : 'text-ink-secondary'}"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M8.625 12a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Zm0 0H8.25m4.125 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Zm0 0H12m4.125 0a.375.375 0 1 1-.75 0 .375.375 0 0 1 .75 0Zm0 0h-.375M21 12c0 4.556-4.03 8.25-9 8.25a9.764 9.764 0 0 1-2.555-.337A5.972 5.972 0 0 1 5.41 20.97a5.969 5.969 0 0 1-.474-.065 4.48 4.48 0 0 0 .978-2.025c.09-.457-.133-.901-.467-1.226C3.93 16.178 3 14.189 3 12c0-4.556 4.03-8.25 9-8.25s9 3.694 9 8.25Z"
						/>
					</svg>
					<span>Ask Copilot</span>
				</a>

				<a
					href={resolve('/(app)/admin/documents')}
					onclick={() => onNavigate?.()}
					aria-current={isDocumentsRoute ? 'page' : undefined}
					class="flex items-center gap-2.5 rounded-xl border px-3 py-2 text-sm font-medium transition-colors duration-150 {isDocumentsRoute
						? 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink'
						: 'border-transparent text-ink-primary hover:bg-cream-canvas/80'}"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="h-4 w-4 shrink-0 {isDocumentsRoute
							? 'text-emerald-brand'
							: 'text-ink-secondary'}"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z"
						/>
					</svg>
					<span>SOP Documents</span>
				</a>

				<a
					href={resolve('/(app)/admin/team')}
					onclick={() => onNavigate?.()}
					aria-current={isTeamRoute ? 'page' : undefined}
					class="flex items-center gap-2.5 rounded-xl border px-3 py-2 text-sm font-medium transition-colors duration-150 {isTeamRoute
						? 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink'
						: 'border-transparent text-ink-primary hover:bg-cream-canvas/80'}"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="h-4 w-4 shrink-0 {isTeamRoute ? 'text-emerald-brand' : 'text-ink-secondary'}"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M15 19.128a9.38 9.38 0 0 0 2.625.372 9.337 9.337 0 0 0 4.121-.952 4.125 4.125 0 0 0-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 0 1 8.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0 1 11.964-3.07M12 6.375a3.375 3.375 0 1 1-6.75 0 3.375 3.375 0 0 1 6.75 0Zm8.25 2.25a2.625 2.625 0 1 1-5.25 0 2.625 2.625 0 0 1 5.25 0Z"
						/>
					</svg>
					<span>Team & Divisions</span>
				</a>

				<a
					href={resolve('/(app)/admin/settings')}
					onclick={() => onNavigate?.()}
					aria-current={isSettingsRoute ? 'page' : undefined}
					class="flex items-center justify-between gap-2 rounded-xl border px-3 py-2 text-sm font-medium transition-colors duration-150 {isSettingsRoute
						? 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink'
						: 'border-transparent text-ink-primary hover:bg-cream-canvas/80'}"
				>
					<span class="flex items-center gap-2.5">
						<svg
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="1.75"
							class="h-4 w-4 shrink-0 {isSettingsRoute
								? 'text-emerald-brand'
								: 'text-ink-secondary'}"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.325.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 0 1 1.37.49l1.296 2.247a1.125 1.125 0 0 1-.26 1.431l-1.003.827c-.293.241-.438.613-.43.992a7.723 7.723 0 0 1 0 .255c-.008.378.137.75.43.991l1.004.827c.424.35.534.955.26 1.43l-1.298 2.247a1.125 1.125 0 0 1-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.47 6.47 0 0 1-.22.128c-.331.183-.581.495-.644.869l-.213 1.281c-.09.543-.56.94-1.11.94h-2.594c-.55 0-1.019-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 0 1-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 0 1-1.369-.49l-1.297-2.247a1.125 1.125 0 0 1 .26-1.431l1.004-.827c.292-.24.437-.613.43-.991a6.932 6.932 0 0 1 0-.255c.007-.38-.138-.751-.43-.992l-1.004-.827a1.125 1.125 0 0 1-.26-1.43l1.297-2.247a1.125 1.125 0 0 1 1.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.086.22-.128.332-.183.582-.495.644-.869l.214-1.28Z"
							/>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z"
							/>
						</svg>
						<span>LLM Settings</span>
					</span>

					{#if authState.organization && !authState.organization.llm_configured}
						<span
							class="rounded-full border border-gold-border bg-gold-tint px-2 py-0.5 text-[11px] font-semibold text-gold-ink"
						>
							Setup
						</span>
					{/if}
				</a>
			</nav>
		{/if}

		<section aria-label="Chat history" class="space-y-1.5">
			<div class="flex items-center justify-between px-2.5 pb-0.5">
				<span class="text-xs font-semibold text-ink-secondary">Recent Chats</span>
				{#if sessionsState.totalItems > 0}
					<span class="text-[11px] font-medium text-ink-muted tabular-nums">
						{sessionsState.totalItems}
					</span>
				{/if}
			</div>

			{#if sessionsState.loading}
				<div class="space-y-1.5 px-1 pt-1" aria-label="Loading chat history">
					<div class="h-11 animate-pulse rounded-xl bg-cream-border/75"></div>
					<div class="h-11 animate-pulse rounded-xl bg-cream-border/65"></div>
					<div class="h-11 animate-pulse rounded-xl bg-cream-border/50"></div>
				</div>
			{:else if sessionsState.error && sessionsState.sessions.length === 0}
				<div class="rounded-xl border border-rose-200 bg-rose-50 p-3 text-xs text-rose-900">
					<p class="leading-relaxed">{sessionsState.error}</p>
					<button
						type="button"
						onclick={handleRetrySessions}
						class="mt-2 font-semibold text-rose-800 underline hover:text-rose-950"
					>
						Try again
					</button>
				</div>
			{:else if sessionsState.sessions.length === 0}
				<div
					class="rounded-xl border border-cream-border bg-cream-canvas/70 px-3.5 py-4 text-xs leading-relaxed text-ink-secondary"
				>
					Your SOP questions will appear here once you start a conversation.
				</div>
			{:else}
				<ul class="space-y-1">
					{#each sessionsState.sessions as session (session.id)}
						<li>
							<button
								type="button"
								onclick={() => void handleSelectSession(session.id)}
								aria-current={isSessionSelected(session.id) ? 'true' : undefined}
								class="group flex w-full flex-col items-start rounded-xl border px-3 py-2 text-left transition-colors duration-150 {isSessionSelected(
									session.id
								)
									? 'border-emerald-brand/25 bg-emerald-tint text-emerald-ink'
									: 'border-transparent text-ink-primary hover:bg-cream-canvas/85'}"
							>
								<span class="line-clamp-1 w-full text-sm font-medium">
									{session.title || 'Untitled conversation'}
								</span>
								<span
									class="mt-0.5 text-[11px] tabular-nums {isSessionSelected(session.id)
										? 'text-emerald-ink/80'
										: 'text-ink-muted'}"
								>
									{formatSessionTimestamp(session.updated_at)}
								</span>
							</button>
						</li>
					{/each}
				</ul>

				{#if sessionsState.hasMore}
					<div class="pt-1">
						<button
							type="button"
							disabled={sessionsState.loadingMore}
							onclick={() => void sessionsState.loadMore()}
							class="inline-flex w-full items-center justify-center gap-2 rounded-xl border border-cream-border-strong/75 bg-cream-canvas px-3 py-2 text-xs font-medium text-ink-secondary transition-colors duration-150 hover:bg-white hover:text-ink-primary disabled:opacity-50"
						>
							{#if sessionsState.loadingMore}
								<Spinner size="sm" />
								<span>Loading...</span>
							{:else}
								<span>Load older chats</span>
							{/if}
						</button>
					</div>
				{/if}
			{/if}
		</section>
	</div>

	<div class="border-t border-cream-border bg-cream-canvas/55 p-3.5">
		<div class="flex items-start gap-2.5">
			<div
				aria-hidden="true"
				class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-emerald-brand/25 bg-emerald-tint text-xs font-semibold text-emerald-ink"
			>
				{userInitials}
			</div>
			<div class="min-w-0 flex-1">
				<div class="flex items-center justify-between gap-1.5">
					<p class="truncate text-sm font-semibold text-ink-primary">
						{authState.user?.name ?? 'Team Member'}
					</p>
					<Badge variant={authState.isAdmin ? 'brand' : 'neutral'} class="shrink-0">
						{authState.isAdmin ? 'Admin' : 'Staff'}
					</Badge>
				</div>
				<p class="truncate text-xs text-ink-muted">{authState.user?.email ?? ''}</p>
			</div>
		</div>

		{#if authState.user?.divisions && authState.user.divisions.length > 0}
			<div class="mt-2.5 flex flex-wrap gap-1.5" aria-label="Assigned divisions">
				{#each authState.user.divisions as division (division.id)}
					<Badge variant="neutral">{division.name}</Badge>
				{/each}
			</div>
		{:else}
			<p class="mt-2 text-[11px] text-ink-muted">General company-wide SOP access</p>
		{/if}

		<button
			type="button"
			onclick={() => void handleSignOut()}
			class="mt-3 inline-flex w-full items-center justify-center gap-2 rounded-xl border border-cream-border-strong bg-cream-canvas px-3 py-2 text-xs font-semibold text-ink-primary transition-colors duration-150 hover:bg-white"
		>
			<svg
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="1.75"
				class="h-4 w-4 text-ink-secondary"
			>
				<path
					stroke-linecap="round"
					stroke-linejoin="round"
					d="M15.75 9V5.25A2.25 2.25 0 0 0 13.5 3h-6a2.25 2.25 0 0 0-2.25 2.25v13.5A2.25 2.25 0 0 0 7.5 21h6a2.25 2.25 0 0 0 2.25-2.25V15m3 0 3-3m0 0-3-3m3 3H9"
				/>
			</svg>
			<span>Sign out</span>
		</button>
	</div>
</div>
