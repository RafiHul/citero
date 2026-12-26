<script lang="ts">
	import { resolve } from '$app/paths';
	import { tick } from 'svelte';
	import { ApiError, askCopilotApi, getSessionMessagesApi } from '#lib/api/index.js';
	import ChatMessageItem from '#lib/components/chat/ChatMessageItem.svelte';
	import CitationPreviewDrawer from '#lib/components/chat/CitationPreviewDrawer.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { sessionsState } from '#lib/state/sessions.svelte.js';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { ChatMessage, Citation } from '#lib/types/index.js';
	import { MAX_QUESTION_LENGTH, STARTER_SOP_PROMPTS } from '#lib/utils/chat-format.js';

	let messages = $state<ChatMessage[]>([]);
	let loadingSession = $state(false);
	let sessionError = $state<string | null>(null);
	let sessionReloadNonce = $state(0);

	let questionDraft = $state('');
	let asking = $state(false);
	let askError = $state<string | null>(null);
	let selectedCitation = $state<Citation | null>(null);

	let threadBottomEl = $state<HTMLDivElement | null>(null);
	let textareaEl = $state<HTMLTextAreaElement | null>(null);

	let lastHydratedSessionId: string | null = null;
	let lastHandledNewChatNonce = sessionsState.newChatNonce;

	const llmConfigured = $derived(Boolean(authState.organization?.llm_configured));
	const trimmedQuestion = $derived(questionDraft.trim());
	const remainingChars = $derived(MAX_QUESTION_LENGTH - questionDraft.length);
	const canSubmit = $derived(
		llmConfigured &&
			!asking &&
			!loadingSession &&
			trimmedQuestion.length > 0 &&
			questionDraft.length <= MAX_QUESTION_LENGTH
	);

	$effect(() => {
		const nonce = sessionsState.newChatNonce;
		if (nonce !== lastHandledNewChatNonce) {
			lastHandledNewChatNonce = nonce;
			lastHydratedSessionId = null;
			messages = [];
			sessionError = null;
			askError = null;
			selectedCitation = null;
			textareaEl?.focus();
		}
	});

	$effect(() => {
		const activeId = sessionsState.activeSessionId;
		const _reload = sessionReloadNonce;
		void _reload;

		if (!activeId) {
			if (lastHydratedSessionId !== null) {
				lastHydratedSessionId = null;
				messages = [];
				sessionError = null;
				askError = null;
				selectedCitation = null;
			}
			return;
		}

		if (activeId === lastHydratedSessionId) {
			return;
		}

		const controller = new AbortController();
		loadingSession = true;
		sessionError = null;
		askError = null;
		selectedCitation = null;

		void getSessionMessagesApi(activeId, controller.signal)
			.then(async (res) => {
				if (controller.signal.aborted) {
					return;
				}
				lastHydratedSessionId = activeId;
				messages = res.messages;
				await scrollToBottom();
			})
			.catch((err: unknown) => {
				if (controller.signal.aborted) {
					return;
				}
				if (err instanceof ApiError) {
					sessionError = err.message;
				} else {
					sessionError = 'Unable to load conversation messages.';
				}
			})
			.finally(() => {
				if (!controller.signal.aborted) {
					loadingSession = false;
				}
			});

		return () => {
			controller.abort();
		};
	});

	async function scrollToBottom(): Promise<void> {
		await tick();
		threadBottomEl?.scrollIntoView({ behavior: 'smooth', block: 'end' });
	}

	function retryLoadSession(): void {
		lastHydratedSessionId = null;
		sessionReloadNonce += 1;
	}

	async function submitQuestion(rawQuestion?: string): Promise<void> {
		const text = (rawQuestion ?? questionDraft).trim();
		if (!text || asking || loadingSession || !llmConfigured) {
			return;
		}
		if (text.length > MAX_QUESTION_LENGTH) {
			askError = `Question cannot exceed ${MAX_QUESTION_LENGTH.toLocaleString('en-US')} characters.`;
			return;
		}

		askError = null;
		const currentSessionId = sessionsState.activeSessionId;
		const optimisticUserMsg: ChatMessage = {
			id: `temp-user-${Date.now()}`,
			sender: 'user',
			is_grounded: true,
			content: text,
			citations: [],
			created_at: new Date().toISOString()
		};

		const previousDraft = questionDraft;
		questionDraft = '';
		messages = [...messages, optimisticUserMsg];
		asking = true;
		await scrollToBottom();

		try {
			const res = await askCopilotApi({
				session_id: currentSessionId,
				question: text
			});

			lastHydratedSessionId = res.session_id;
			messages = [...messages, res.message];

			const existingTitle = sessionsState.sessions.find((s) => s.id === res.session_id)?.title;
			const derivedTitle =
				existingTitle ?? (text.length > 96 ? `${text.slice(0, 96).trim()}...` : text);

			sessionsState.upsertSession({
				id: res.session_id,
				title: derivedTitle,
				updated_at: res.message.created_at
			});

			await scrollToBottom();
		} catch (err) {
			messages = messages.filter((m) => m.id !== optimisticUserMsg.id);
			questionDraft = previousDraft || text;

			if (err instanceof ApiError) {
				if (err.code === 'LLM_NOT_CONFIGURED') {
					await authState.refreshMe();
					askError = 'Copilot LLM settings are not configured for this workspace yet.';
				} else if (err.code === 'TOO_MANY_REQUESTS') {
					const waitHint = err.retryAfterSeconds ? ` Try again in ${err.retryAfterSeconds}s.` : '';
					askError = `${err.message}${waitHint}`;
					toast.error(askError);
				} else {
					askError = err.message;
				}
			} else {
				askError =
					'Unable to reach the Copilot service. Please check your connection and try again.';
			}
		} finally {
			asking = false;
		}
	}

	function handleFormSubmit(event: SubmitEvent): void {
		event.preventDefault();
		void submitQuestion();
	}

	function handleComposerKeydown(event: KeyboardEvent): void {
		if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
			event.preventDefault();
			if (canSubmit) {
				void submitQuestion();
			}
		}
	}

	function handleStarterClick(promptText: string): void {
		if (!llmConfigured || asking) {
			questionDraft = promptText;
			textareaEl?.focus();
			return;
		}
		void submitQuestion(promptText);
	}
</script>

<svelte:head>
	<title>
		{sessionsState.activeSession?.title
			? `${sessionsState.activeSession.title} — Citero Copilot`
			: 'Ask Copilot — Citero'}
	</title>
</svelte:head>

<div class="flex min-h-0 flex-1 flex-col">
	{#if !llmConfigured}
		<div class="border-b border-gold-border bg-gold-tint px-6 py-3.5 text-sm text-gold-ink">
			<div class="mx-auto flex max-w-3xl flex-wrap items-center justify-between gap-3">
				<div class="flex items-start gap-2.5">
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="1.75"
						class="mt-0.5 h-5 w-5 shrink-0 text-gold-ink"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z"
						/>
					</svg>
					<div>
						{#if authState.isAdmin}
							<p class="font-semibold">Complete LLM setup to activate SOP Copilot</p>
							<p class="text-xs leading-relaxed text-gold-ink/90">
								Connect an OpenAI-compatible Base URL, API key, and model before team members can
								ask SOP questions.
							</p>
						{:else}
							<p class="font-semibold">SOP Copilot is not active yet</p>
							<p class="text-xs leading-relaxed text-gold-ink/90">
								Contact your organization Admin to complete the Copilot LLM provider configuration.
							</p>
						{/if}
					</div>
				</div>

				{#if authState.isAdmin}
					<a
						href={resolve('/(app)/admin/settings')}
						class="inline-flex shrink-0 items-center gap-1.5 rounded-xl bg-emerald-brand px-3.5 py-2 text-xs font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover"
					>
						<span>Configure LLM Settings</span>
						<svg
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							class="h-3.5 w-3.5"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								d="M13.5 4.5 21 12m0 0-7.5 7.5M21 12H3"
							/>
						</svg>
					</a>
				{/if}
			</div>
		</div>
	{/if}

	<div class="flex-1 overflow-y-auto px-4 py-6 sm:px-6 lg:px-10">
		<div class="mx-auto flex w-full max-w-3xl flex-col">
			{#if loadingSession}
				<div class="space-y-5 py-4" aria-label="Loading conversation">
					<div class="ml-auto h-14 w-2/3 animate-pulse rounded-2xl bg-cream-surface"></div>
					<div class="space-y-3 rounded-2xl border border-cream-border bg-white p-6">
						<div class="h-4 w-36 animate-pulse rounded bg-cream-border"></div>
						<div class="h-4 w-full animate-pulse rounded bg-cream-surface"></div>
						<div class="h-4 w-11/12 animate-pulse rounded bg-cream-surface"></div>
						<div class="h-4 w-3/4 animate-pulse rounded bg-cream-surface"></div>
						<div class="pt-2">
							<div class="h-6 w-52 animate-pulse rounded-full bg-cream-border"></div>
						</div>
					</div>
				</div>
			{:else if sessionError}
				<div
					role="alert"
					class="my-6 rounded-2xl border border-rose-200 bg-rose-50 p-6 text-sm text-rose-900"
				>
					<p class="font-semibold">Could not load conversation history</p>
					<p class="mt-1 text-rose-800">{sessionError}</p>
					<div class="mt-4 flex flex-wrap gap-2.5">
						<button
							type="button"
							onclick={retryLoadSession}
							class="rounded-xl border border-rose-300 bg-white px-4 py-2 text-xs font-semibold text-rose-900 hover:bg-rose-100/50"
						>
							Try again
						</button>
						<button
							type="button"
							onclick={() => sessionsState.startNewChat()}
							class="rounded-xl bg-emerald-brand px-4 py-2 text-xs font-semibold text-cream-canvas hover:bg-emerald-brand-hover"
						>
							Start a new chat
						</button>
					</div>
				</div>
			{:else if messages.length === 0 && !asking}
				<div class="py-6 sm:py-10">
					<div class="max-w-2xl">
						<h1 class="text-2xl font-semibold tracking-tight text-ink-primary">
							Ask your official company SOPs
						</h1>
						<p class="mt-2 text-sm leading-relaxed text-ink-secondary">
							Every answer is strictly grounded in published documents you are authorized to access,
							complete with clickable page and section citations.
						</p>

						<div class="mt-4 flex flex-wrap items-center gap-1.5">
							<span class="mr-1 text-xs font-medium text-ink-muted">Active search scope:</span>
							<Badge variant="brand">All-Staff SOPs</Badge>
							{#each authState.user?.divisions ?? [] as division (division.id)}
								<Badge variant="neutral">{division.name}</Badge>
							{/each}
							{#if authState.isAdmin}
								<Badge variant="warning">Admin-Only SOPs</Badge>
							{/if}
						</div>
					</div>

					<div class="mt-8 space-y-2.5">
						<p class="text-xs font-semibold text-ink-secondary">Suggested SOP questions</p>
						<div class="grid gap-3 sm:grid-cols-3">
							{#each STARTER_SOP_PROMPTS as item (item.id)}
								<button
									type="button"
									disabled={!llmConfigured}
									onclick={() => handleStarterClick(item.prompt)}
									class="flex flex-col justify-between rounded-2xl border border-cream-border bg-white p-4 text-left transition-colors duration-150 hover:border-emerald-brand/40 hover:bg-emerald-tint/35 disabled:cursor-not-allowed disabled:opacity-55"
								>
									<span class="text-sm font-semibold text-ink-primary">{item.title}</span>
									<span class="mt-2 line-clamp-3 text-xs leading-relaxed text-ink-secondary">
										{item.prompt}
									</span>
								</button>
							{/each}
						</div>
					</div>
				</div>
			{:else}
				<div class="space-y-5 pb-4">
					{#each messages as message (message.id)}
						<ChatMessageItem
							{message}
							activeChunkId={selectedCitation?.chunk_id ?? null}
							onSelectCitation={(citation: Citation) => {
								selectedCitation = citation;
							}}
						/>
					{/each}

					{#if asking}
						<div
							aria-live="polite"
							class="flex items-center gap-3 rounded-2xl border border-cream-border bg-white px-5 py-4 text-sm text-ink-secondary"
						>
							<Spinner size="sm" class="text-emerald-brand" />
							<span>Searching official SOP documents and verifying citations...</span>
						</div>
					{/if}
				</div>
			{/if}

			<div bind:this={threadBottomEl}></div>
		</div>
	</div>

	<div class="border-t border-cream-border bg-cream-canvas px-4 py-4 sm:px-6 lg:px-10">
		<div class="mx-auto w-full max-w-3xl">
			{#if askError}
				<div
					role="alert"
					class="mb-3 flex items-start justify-between gap-3 rounded-xl border border-rose-200 bg-rose-50 px-4 py-2.5 text-xs text-rose-900"
				>
					<span>{askError}</span>
					<button
						type="button"
						onclick={() => (askError = null)}
						aria-label="Dismiss error"
						class="shrink-0 font-semibold text-rose-800 hover:text-rose-950"
					>
						Dismiss
					</button>
				</div>
			{/if}

			<form
				onsubmit={handleFormSubmit}
				class="rounded-2xl border border-cream-border-strong bg-white p-2.5 focus-within:border-emerald-brand focus-within:ring-1 focus-within:ring-emerald-brand"
			>
				<label for="copilot-question-input" class="sr-only">Ask an SOP question</label>
				<textarea
					bind:this={textareaEl}
					id="copilot-question-input"
					rows="2"
					maxlength={MAX_QUESTION_LENGTH}
					disabled={!llmConfigured || asking}
					placeholder={llmConfigured
						? 'Ask a question about company procedures, policies, or workflows...'
						: 'Copilot input is disabled until LLM settings are configured...'}
					bind:value={questionDraft}
					onkeydown={handleComposerKeydown}
					class="block max-h-40 w-full resize-none border-0 bg-transparent px-2.5 py-1.5 text-sm text-ink-primary placeholder:text-ink-muted focus:ring-0 disabled:cursor-not-allowed disabled:opacity-60"
				></textarea>

				<div class="mt-1.5 flex items-center justify-between gap-3 px-2 pt-1">
					<div class="flex items-center gap-3 text-xs text-ink-muted">
						<span>Press <kbd class="font-sans font-semibold">Enter</kbd> to send</span>
						{#if questionDraft.length > 1500}
							<span
								class="tabular-nums {remainingChars < 100
									? 'font-semibold text-rose-700'
									: 'text-ink-secondary'}"
							>
								{questionDraft.length.toLocaleString('en-US')} / {MAX_QUESTION_LENGTH.toLocaleString(
									'en-US'
								)}
							</span>
						{/if}
					</div>

					<button
						type="submit"
						disabled={!canSubmit}
						class="inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2 text-xs font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover disabled:cursor-not-allowed disabled:opacity-45"
					>
						{#if asking}
							<Spinner size="sm" />
							<span>Searching...</span>
						{:else}
							<span>Ask Copilot</span>
							<svg
								viewBox="0 0 24 24"
								fill="none"
								stroke="currentColor"
								stroke-width="2"
								class="h-3.5 w-3.5"
							>
								<path
									stroke-linecap="round"
									stroke-linejoin="round"
									d="M6 12 3.269 3.125A59.769 59.769 0 0 1 21.485 12 59.768 59.768 0 0 1 3.27 20.875L5.999 12Zm0 0h7.5"
								/>
							</svg>
						{/if}
					</button>
				</div>
			</form>
		</div>
	</div>
</div>

<CitationPreviewDrawer citation={selectedCitation} onClose={() => (selectedCitation = null)} />
