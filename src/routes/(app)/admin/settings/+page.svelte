<script lang="ts">
	import { ApiError, getLLMSettingsApi, updateLLMSettingsApi } from '#lib/api/index.js';
	import Badge from '#lib/components/ui/Badge.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { FieldErrors, LLMSettings } from '#lib/types/index.js';
	import { formatSessionTimestamp } from '#lib/utils/date.js';
	import {
		DEFAULT_LLM_MAX_TOKENS,
		DEFAULT_LLM_TEMPERATURE,
		LLM_PROVIDER_PRESETS,
		type LLMProviderPreset,
		validateLLMSettingsDraft
	} from '#lib/utils/llm-settings.js';

	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let isConfigured = $state(false);
	let savedSettings = $state<LLMSettings | null>(null);

	let baseUrl = $state('');
	let apiKey = $state('');
	let showApiKey = $state(false);
	let modelName = $state('');
	let temperatureInput = $state(String(DEFAULT_LLM_TEMPERATURE));
	let maxTokensInput = $state(String(DEFAULT_LLM_MAX_TOKENS));
	let advancedOpen = $state(false);

	let saving = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});
	let didInitLoad = false;

	const isDirty = $derived.by(() => {
		const cleanTemp = temperatureInput.trim();
		const cleanTokens = maxTokensInput.trim();

		if (!savedSettings) {
			return (
				baseUrl.trim() !== '' ||
				apiKey.trim() !== '' ||
				modelName.trim() !== '' ||
				cleanTemp !== String(DEFAULT_LLM_TEMPERATURE) ||
				cleanTokens !== String(DEFAULT_LLM_MAX_TOKENS)
			);
		}
		return (
			baseUrl.trim() !== savedSettings.base_url ||
			apiKey.trim() !== '' ||
			modelName.trim() !== savedSettings.model_name ||
			cleanTemp === '' ||
			Number(cleanTemp) !== Number(savedSettings.temperature.toFixed(2)) ||
			cleanTokens === '' ||
			Number(cleanTokens) !== savedSettings.max_tokens
		);
	});

	const hasCustomAdvanced = $derived(
		temperatureInput.trim() !== String(DEFAULT_LLM_TEMPERATURE) ||
			maxTokensInput.trim() !== String(DEFAULT_LLM_MAX_TOKENS)
	);

	$effect(() => {
		if (!didInitLoad) {
			didInitLoad = true;
			void fetchSettings();
		}
	});

	function hydrateForm(configured: boolean, settings: LLMSettings | null): void {
		isConfigured = configured;
		savedSettings = settings;
		apiKey = '';
		showApiKey = false;

		if (settings) {
			baseUrl = settings.base_url;
			modelName = settings.model_name;
			temperatureInput = String(Number(settings.temperature.toFixed(2)));
			maxTokensInput = String(settings.max_tokens);
		} else {
			baseUrl = '';
			modelName = '';
			temperatureInput = String(DEFAULT_LLM_TEMPERATURE);
			maxTokensInput = String(DEFAULT_LLM_MAX_TOKENS);
		}
	}

	async function fetchSettings(): Promise<void> {
		loading = true;
		loadError = null;
		try {
			const res = await getLLMSettingsApi();
			hydrateForm(res.is_configured, res.settings);
		} catch (err) {
			if (err instanceof ApiError) {
				loadError = err.message;
			} else {
				loadError = 'Unable to load LLM settings from the server.';
			}
		} finally {
			loading = false;
		}
	}

	function applyPreset(preset: LLMProviderPreset): void {
		baseUrl = preset.baseUrl;
		if (!modelName.trim()) {
			modelName = preset.exampleModel;
		}
		if (fieldErrors.base_url) {
			const rest = { ...fieldErrors };
			delete rest.base_url;
			fieldErrors = rest;
		}
	}

	function resetAdvancedDefaults(): void {
		temperatureInput = String(DEFAULT_LLM_TEMPERATURE);
		maxTokensInput = String(DEFAULT_LLM_MAX_TOKENS);
	}

	function discardChanges(): void {
		formError = '';
		fieldErrors = {};
		hydrateForm(isConfigured, savedSettings);
	}

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (saving) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const validated = validateLLMSettingsDraft({
			baseUrl,
			apiKey,
			modelName,
			temperatureInput,
			maxTokensInput,
			isAlreadyConfigured: isConfigured
		});

		if (Object.keys(validated.errors).length > 0) {
			fieldErrors = validated.errors;
			if (validated.errors.temperature || validated.errors.max_tokens) {
				advancedOpen = true;
			}
			return;
		}

		saving = true;
		try {
			const payload = {
				base_url: validated.cleanBaseUrl,
				model_name: validated.cleanModelName,
				temperature: validated.temperature,
				max_tokens: validated.maxTokens,
				...(validated.cleanApiKey ? { api_key: validated.cleanApiKey } : {})
			};

			const res = await updateLLMSettingsApi(payload);
			hydrateForm(res.is_configured, res.settings);
			await authState.refreshMe();
			toast.success('Copilot LLM configuration saved.');
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
					if (err.fieldErrors.temperature || err.fieldErrors.max_tokens) {
						advancedOpen = true;
					}
				} else {
					formError = err.message;
				}
			} else {
				formError = 'Network error while saving LLM configuration.';
			}
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>LLM Settings — Citero Admin</title>
</svelte:head>

<div class="mx-auto w-full max-w-3xl px-6 py-8 lg:px-10 lg:py-10">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="max-w-xl">
			<h1 class="text-2xl font-semibold tracking-tight text-ink-primary">Copilot LLM Settings</h1>
			<p class="mt-1.5 text-sm leading-relaxed text-ink-secondary">
				Connect an OpenAI-compatible chat completion provider to generate grounded SOP answers for
				<span class="font-medium text-ink-primary">
					{authState.organization?.name ?? 'your workspace'}
				</span>.
			</p>
			{#if !loading && savedSettings?.updated_at}
				<p class="mt-1.5 text-xs text-ink-muted tabular-nums">
					Last updated {formatSessionTimestamp(savedSettings.updated_at)}
				</p>
			{/if}
		</div>

		{#if loading}
			<div class="h-6 w-28 animate-pulse rounded-full bg-cream-border"></div>
		{:else if isConfigured}
			<Badge variant="success">
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="2"
					class="h-3.5 w-3.5"
				>
					<path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" />
				</svg>
				Configured
			</Badge>
		{:else}
			<Badge variant="warning">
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
						d="M12 9v3.75m9-.75a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9 3.75h.008v.008H12v-.008Z"
					/>
				</svg>
				Not Configured
			</Badge>
		{/if}
	</header>

	{#if loading}
		<div
			aria-label="Loading LLM configuration"
			class="mt-7 space-y-6 rounded-2xl border border-cream-border bg-white p-6 sm:p-7"
		>
			<div class="space-y-2">
				<div class="h-4 w-28 animate-pulse rounded bg-cream-border"></div>
				<div class="h-10 w-full animate-pulse rounded-xl bg-cream-surface"></div>
			</div>
			<div class="space-y-2">
				<div class="h-4 w-24 animate-pulse rounded bg-cream-border"></div>
				<div class="h-10 w-full animate-pulse rounded-xl bg-cream-surface"></div>
			</div>
			<div class="space-y-2">
				<div class="h-4 w-32 animate-pulse rounded bg-cream-border"></div>
				<div class="h-10 w-full animate-pulse rounded-xl bg-cream-surface"></div>
			</div>
			<div class="h-10 w-44 animate-pulse rounded-xl bg-cream-border"></div>
		</div>
	{:else if loadError}
		<div
			role="alert"
			class="mt-7 rounded-2xl border border-rose-200 bg-rose-50 p-6 text-sm text-rose-900"
		>
			<p class="font-semibold">Failed to load LLM configuration</p>
			<p class="mt-1 text-rose-800">{loadError}</p>
			<button
				type="button"
				onclick={() => void fetchSettings()}
				class="mt-4 inline-flex items-center gap-2 rounded-xl border border-rose-300 bg-white px-4 py-2 text-xs font-semibold text-rose-900 transition-colors duration-150 hover:bg-rose-100/50"
			>
				Try again
			</button>
		</div>
	{:else}
		{#if !isConfigured}
			<div
				class="mt-6 rounded-2xl border border-gold-border bg-gold-tint px-5 py-4 text-sm text-gold-ink"
			>
				<p class="font-semibold">Copilot chat is currently inactive</p>
				<p class="mt-1 text-xs leading-relaxed">
					Team members cannot ask SOP questions until an OpenAI-compatible Base URL, API key, and
					model name are saved below.
				</p>
			</div>
		{/if}

		<form
			onsubmit={handleSubmit}
			novalidate
			class="mt-6 rounded-2xl border border-cream-border bg-white p-6 sm:p-7"
		>
			{#if formError}
				<div
					role="alert"
					class="mb-6 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
				>
					{formError}
				</div>
			{/if}

			<div class="space-y-5">
				<div>
					<div class="flex flex-wrap items-center justify-between gap-2">
						<label for="llm-base-url" class="block text-sm font-medium text-ink-primary">
							Provider Base URL
						</label>
						<div class="flex flex-wrap items-center gap-1.5">
							<span class="text-xs text-ink-muted">Quick fill:</span>
							{#each LLM_PROVIDER_PRESETS as preset (preset.id)}
								<button
									type="button"
									onclick={() => applyPreset(preset)}
									class="rounded-full border px-2.5 py-0.5 text-xs font-medium transition-colors duration-150 {baseUrl.trim() ===
									preset.baseUrl
										? 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink'
										: 'border-cream-border-strong/75 bg-cream-surface text-ink-secondary hover:bg-cream-border/50 hover:text-ink-primary'}"
								>
									{preset.label}
								</button>
							{/each}
						</div>
					</div>

					<input
						id="llm-base-url"
						type="url"
						spellcheck="false"
						autocapitalize="none"
						placeholder="https://openrouter.ai/api/v1"
						bind:value={baseUrl}
						aria-invalid={Boolean(fieldErrors.base_url)}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
					/>
					{#if fieldErrors.base_url}
						<p class="mt-1.5 text-xs font-medium text-rose-700">{fieldErrors.base_url}</p>
					{:else}
						<p class="mt-1.5 text-xs text-ink-muted">
							Public OpenAI-compatible API base URL (without `/chat/completions`). Localhost and
							private network addresses are blocked for security.
						</p>
					{/if}
				</div>

				<div>
					<div class="flex flex-wrap items-center justify-between gap-2">
						<label for="llm-api-key" class="block text-sm font-medium text-ink-primary">
							API Key
						</label>
						{#if isConfigured && savedSettings?.api_key_masked}
							<span
								class="rounded-md border border-cream-border bg-cream-surface px-2 py-0.5 font-mono text-xs text-ink-secondary"
							>
								Stored: {savedSettings.api_key_masked}
							</span>
						{/if}
					</div>

					<div class="relative mt-1.5">
						<input
							id="llm-api-key"
							type={showApiKey ? 'text' : 'password'}
							autocomplete="off"
							spellcheck="false"
							autocapitalize="none"
							placeholder={isConfigured && savedSettings?.api_key_masked
								? `${savedSettings.api_key_masked} — enter a new key to replace`
								: 'sk-or-v1-...'}
							bind:value={apiKey}
							aria-invalid={Boolean(fieldErrors.api_key)}
							class="block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 py-2.5 pr-11 pl-3.5 font-mono text-sm text-ink-primary placeholder:font-sans placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
						/>
						<button
							type="button"
							onclick={() => (showApiKey = !showApiKey)}
							aria-label={showApiKey ? 'Hide API key' : 'Show API key'}
							class="absolute inset-y-0 right-0 flex items-center px-3 text-ink-muted transition-colors duration-150 hover:text-ink-primary"
						>
							{#if showApiKey}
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
										d="M3.98 8.223A10.477 10.477 0 0 0 1.934 12C3.226 16.338 7.244 19.5 12 19.5c.993 0 1.953-.138 2.863-.395M6.228 6.228A10.451 10.451 0 0 1 12 4.5c4.756 0 8.773 3.162 10.065 7.498a10.522 10.522 0 0 1-4.293 5.774M6.228 6.228 3 3m3.228 3.228 3.65 3.65m7.894 7.894L21 21m-3.228-3.228-3.65-3.65m0 0a3 3 0 1 0-4.243-4.243m4.242 4.242L9.88 9.88"
									/>
								</svg>
							{:else}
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
										d="M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178Z"
									/>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z"
									/>
								</svg>
							{/if}
						</button>
					</div>

					{#if fieldErrors.api_key}
						<p class="mt-1.5 text-xs font-medium text-rose-700">{fieldErrors.api_key}</p>
					{:else if isConfigured}
						<p class="mt-1.5 text-xs text-ink-muted">
							Leave blank to keep the existing encrypted API key.
						</p>
					{:else}
						<p class="mt-1.5 text-xs text-ink-muted">
							Encrypted at rest with AES-256-GCM and never returned in plain text.
						</p>
					{/if}
				</div>

				<div>
					<label for="llm-model-name" class="block text-sm font-medium text-ink-primary">
						Model Name
					</label>
					<input
						id="llm-model-name"
						type="text"
						spellcheck="false"
						autocapitalize="none"
						maxlength="150"
						placeholder="openai/gpt-4o-mini"
						bind:value={modelName}
						aria-invalid={Boolean(fieldErrors.model_name)}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 font-mono text-sm text-ink-primary placeholder:font-sans placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
					/>
					{#if fieldErrors.model_name}
						<p class="mt-1.5 text-xs font-medium text-rose-700">{fieldErrors.model_name}</p>
					{:else}
						<p class="mt-1.5 text-xs text-ink-muted">
							Exact model ID supported by your provider (e.g., <code class="font-mono">
								openai/gpt-4o-mini
							</code>
							or <code class="font-mono">gpt-4o-mini</code>).
						</p>
					{/if}
				</div>

				<div class="border-t border-cream-border pt-4">
					<button
						type="button"
						aria-expanded={advancedOpen}
						onclick={() => (advancedOpen = !advancedOpen)}
						class="flex w-full items-center justify-between gap-3 rounded-xl px-2 py-1.5 text-left transition-colors duration-150 hover:bg-cream-surface/70"
					>
						<div>
							<span class="text-sm font-medium text-ink-primary">Advanced Parameters</span>
							<span class="ml-2 text-xs text-ink-muted tabular-nums">
								Temp {temperatureInput || DEFAULT_LLM_TEMPERATURE} • Max {maxTokensInput ||
									DEFAULT_LLM_MAX_TOKENS} tokens
							</span>
						</div>
						<svg
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="1.75"
							class="h-4 w-4 shrink-0 text-ink-secondary transition-transform duration-150 {advancedOpen
								? 'rotate-180'
								: ''}"
						>
							<path stroke-linecap="round" stroke-linejoin="round" d="m19.5 8.25-7.5 7.5-7.5-7.5" />
						</svg>
					</button>

					{#if advancedOpen}
						<div class="mt-4 space-y-4 px-2">
							<div class="grid gap-4 sm:grid-cols-2">
								<div>
									<label for="llm-temperature" class="block text-sm font-medium text-ink-primary">
										Temperature
									</label>
									<input
										id="llm-temperature"
										type="number"
										min="0"
										max="2"
										step="0.05"
										value={temperatureInput}
										oninput={(e) => (temperatureInput = e.currentTarget.value)}
										aria-invalid={Boolean(fieldErrors.temperature)}
										class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary tabular-nums focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
									/>
									{#if fieldErrors.temperature}
										<p class="mt-1.5 text-xs font-medium text-rose-700">
											{fieldErrors.temperature}
										</p>
									{:else}
										<p class="mt-1.5 text-xs text-ink-muted">
											0.0 – 2.0. Keep at <span class="font-medium">0.1</span> for strict SOP grounding.
										</p>
									{/if}
								</div>

								<div>
									<label for="llm-max-tokens" class="block text-sm font-medium text-ink-primary">
										Max Completion Tokens
									</label>
									<input
										id="llm-max-tokens"
										type="number"
										min="64"
										max="16384"
										step="64"
										value={maxTokensInput}
										oninput={(e) => (maxTokensInput = e.currentTarget.value)}
										aria-invalid={Boolean(fieldErrors.max_tokens)}
										class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary tabular-nums focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
									/>
									{#if fieldErrors.max_tokens}
										<p class="mt-1.5 text-xs font-medium text-rose-700">
											{fieldErrors.max_tokens}
										</p>
									{:else}
										<p class="mt-1.5 text-xs text-ink-muted">
											64 – 16,384 tokens per Copilot response (default 1,024).
										</p>
									{/if}
								</div>
							</div>

							{#if hasCustomAdvanced}
								<button
									type="button"
									onclick={resetAdvancedDefaults}
									class="text-xs font-medium text-emerald-brand hover:text-emerald-brand-hover"
								>
									Reset to recommended defaults (0.1 temperature, 1,024 max tokens)
								</button>
							{/if}
						</div>
					{/if}
				</div>
			</div>

			<div
				class="mt-7 flex flex-wrap items-center justify-end gap-3 border-t border-cream-border pt-5"
			>
				{#if isDirty}
					<button
						type="button"
						disabled={saving}
						onclick={discardChanges}
						class="rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2.5 text-sm font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-border/60 disabled:opacity-50"
					>
						Discard changes
					</button>
				{/if}

				<button
					type="submit"
					disabled={saving || (isConfigured && !isDirty)}
					class="inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-brand px-5 py-2.5 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover disabled:cursor-not-allowed disabled:opacity-55"
				>
					{#if saving}
						<Spinner size="sm" />
						<span>Saving configuration...</span>
					{:else}
						<span>Save LLM Configuration</span>
					{/if}
				</button>
			</div>
		</form>

		<section
			aria-label="Vector embedding architecture note"
			class="mt-5 rounded-2xl border border-cream-border bg-cream-surface/75 p-5"
		>
			<div class="flex items-start gap-3">
				<svg
					viewBox="0 0 24 24"
					fill="none"
					stroke="currentColor"
					stroke-width="1.75"
					class="mt-0.5 h-5 w-5 shrink-0 text-emerald-brand"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						d="m11.25 11.25.041-.02a.75.75 0 0 1 1.063.852l-.708 2.836a.75.75 0 0 0 1.063.853l.041-.021M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Zm-9-3.75h.008v.008H12V8.25Z"
					/>
				</svg>
				<div class="text-xs leading-relaxed text-ink-secondary">
					<p class="font-semibold text-ink-primary">
						Switching chat models does not require re-indexing SOP documents
					</p>
					<p class="mt-0.5">
						SOP vector search uses a fixed platform embedding model (<code class="font-mono">
							openai/text-embedding-3-small
						</code>, 1,536 dimensions), so you can switch chat completion providers or models here
						at any time without re-uploading documents.
					</p>
				</div>
			</div>
		</section>
	{/if}
</div>
