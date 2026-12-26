<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError } from '#lib/api/index.js';
	import AuthSplitShell from '#lib/components/auth/AuthSplitShell.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { FieldErrors } from '#lib/types/index.js';

	let organizationSlug = $state('');
	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});
	let lockoutSeconds = $state(0);

	$effect(() => {
		void authState.init().then(() => {
			if (authState.isAuthenticated) {
				void goto(resolve('/(app)/copilot'), { replaceState: true });
			}
		});
	});

	$effect(() => {
		if (lockoutSeconds <= 0) {
			return;
		}
		const timer = window.setInterval(() => {
			if (lockoutSeconds <= 1) {
				lockoutSeconds = 0;
				window.clearInterval(timer);
			} else {
				lockoutSeconds -= 1;
			}
		}, 1000);

		return () => {
			window.clearInterval(timer);
		};
	});

	function formatCountdown(totalSeconds: number): string {
		const mins = Math.floor(totalSeconds / 60);
		const secs = totalSeconds % 60;
		if (mins <= 0) {
			return `${secs}s`;
		}
		return `${mins}m ${secs}s`;
	}

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting || lockoutSeconds > 0) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const cleanSlug = organizationSlug.trim().toLowerCase();
		const cleanEmail = email.trim().toLowerCase();
		const localErrors: FieldErrors = {};

		if (!cleanSlug) {
			localErrors.organization_slug = 'Organization slug is required';
		}
		if (!cleanEmail) {
			localErrors.email = 'Work email is required';
		}
		if (!password) {
			localErrors.password = 'Password is required';
		}

		if (Object.keys(localErrors).length > 0) {
			fieldErrors = localErrors;
			return;
		}

		submitting = true;
		try {
			await authState.login({
				organization_slug: cleanSlug,
				email: cleanEmail,
				password
			});
			toast.success(`Welcome back, ${authState.user?.name ?? 'teammate'}.`);
			await goto(resolve('/(app)/copilot'));
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
				} else if (err.code === 'TOO_MANY_REQUESTS') {
					lockoutSeconds = err.retryAfterSeconds ?? 60;
					formError = err.message;
				} else {
					formError = err.message;
				}
			} else {
				formError = 'Network error while reaching the Citero server.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Sign In to Workspace — Citero</title>
</svelte:head>

<AuthSplitShell
	heading="Sign in to your workspace"
	subheading="Enter your organization slug and work credentials to access SOP Copilot."
>
	{#if lockoutSeconds > 0}
		<div
			role="alert"
			class="mb-5 rounded-xl border border-gold-border bg-gold-tint px-4 py-3 text-sm text-gold-ink"
		>
			<p class="font-semibold">Sign-in temporarily locked</p>
			<p class="mt-0.5 text-xs leading-relaxed">
				{formError || 'Too many failed attempts.'} Please try again in
				<span class="font-semibold tabular-nums">{formatCountdown(lockoutSeconds)}</span>.
			</p>
		</div>
	{:else if formError}
		<div
			role="alert"
			class="mb-5 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
		>
			{formError}
		</div>
	{/if}

	<form onsubmit={handleSubmit} novalidate class="space-y-4">
		<div>
			<label for="login-org-slug" class="block text-sm font-medium text-ink-primary">
				Organization Slug
			</label>
			<input
				id="login-org-slug"
				type="text"
				autocomplete="organization"
				autocapitalize="none"
				spellcheck="false"
				placeholder="acme-health-clinic"
				bind:value={organizationSlug}
				aria-invalid={Boolean(fieldErrors.organization_slug)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.organization_slug}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.organization_slug}</p>
			{/if}
		</div>

		<div>
			<label for="login-email" class="block text-sm font-medium text-ink-primary">Work Email</label>
			<input
				id="login-email"
				type="email"
				autocomplete="email"
				placeholder="name@company.com"
				bind:value={email}
				aria-invalid={Boolean(fieldErrors.email)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.email}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.email}</p>
			{/if}
		</div>

		<div>
			<label for="login-password" class="block text-sm font-medium text-ink-primary">
				Password
			</label>
			<div class="relative mt-1.5">
				<input
					id="login-password"
					type={showPassword ? 'text' : 'password'}
					autocomplete="current-password"
					placeholder="Enter your password"
					bind:value={password}
					aria-invalid={Boolean(fieldErrors.password)}
					class="block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 py-2.5 pr-11 pl-3.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
				/>
				<button
					type="button"
					onclick={() => (showPassword = !showPassword)}
					aria-label={showPassword ? 'Hide password' : 'Show password'}
					class="absolute inset-y-0 right-0 flex items-center px-3 text-ink-muted transition-colors duration-150 hover:text-ink-primary"
				>
					{#if showPassword}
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
			{#if fieldErrors.password}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.password}</p>
			{/if}
		</div>

		<button
			type="submit"
			disabled={submitting || lockoutSeconds > 0}
			class="mt-2 inline-flex w-full items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2.5 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover disabled:cursor-not-allowed disabled:opacity-55"
		>
			{#if submitting}
				<Spinner size="sm" />
				<span>Verifying session...</span>
			{:else}
				<span>Sign In to Workspace</span>
			{/if}
		</button>
	</form>

	{#snippet footer()}
		Don’t have an organization workspace yet?
		<a
			href={resolve('/register')}
			class="ml-1 font-semibold text-emerald-brand underline decoration-emerald-brand/40 hover:text-emerald-brand-hover"
		>
			Register a new organization
		</a>
	{/snippet}
</AuthSplitShell>
