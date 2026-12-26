<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ApiError } from '#lib/api/index.js';
	import AuthSplitShell from '#lib/components/auth/AuthSplitShell.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { FieldErrors } from '#lib/types/index.js';
	import { evaluatePasswordRules } from '#lib/utils/password.js';
	import { isValidOrganizationSlug, toOrganizationSlug } from '#lib/utils/slug.js';

	let organizationName = $state('');
	let organizationSlug = $state('');
	let slugManuallyEdited = $state(false);
	let adminName = $state('');
	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});

	const passwordCheck = $derived(evaluatePasswordRules(password));

	$effect(() => {
		void authState.init().then(() => {
			if (authState.isAuthenticated) {
				void goto(resolve('/(app)/copilot'), { replaceState: true });
			}
		});
	});

	function handleOrgNameInput(value: string): void {
		organizationName = value;
		if (!slugManuallyEdited) {
			organizationSlug = toOrganizationSlug(value);
		}
	}

	function handleSlugInput(value: string): void {
		slugManuallyEdited = true;
		organizationSlug = value.toLowerCase().replace(/[^a-z0-9-]/g, '');
	}

	function resetAutoSlug(): void {
		slugManuallyEdited = false;
		organizationSlug = toOrganizationSlug(organizationName);
	}

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const cleanOrgName = organizationName.trim();
		const cleanSlug = organizationSlug.trim().toLowerCase();
		const cleanAdminName = adminName.trim();
		const cleanEmail = email.trim().toLowerCase();
		const localErrors: FieldErrors = {};

		if (!cleanOrgName) {
			localErrors.organization_name = 'Organization name is required';
		}
		if (!isValidOrganizationSlug(cleanSlug)) {
			localErrors.organization_slug =
				'Slug must be 3–100 characters (lowercase letters, numbers, and single hyphens)';
		}
		if (!cleanAdminName) {
			localErrors.admin_name = 'Admin full name is required';
		}
		if (!cleanEmail || !cleanEmail.includes('@')) {
			localErrors.email = 'Enter a valid email address';
		}
		if (!passwordCheck.isValid) {
			localErrors.password =
				'Password must be at least 10 characters with letters and numbers or symbols';
		}

		if (Object.keys(localErrors).length > 0) {
			fieldErrors = localErrors;
			return;
		}

		submitting = true;
		try {
			await authState.registerOrg({
				organization_name: cleanOrgName,
				organization_slug: cleanSlug,
				admin_name: cleanAdminName,
				email: cleanEmail,
				password
			});
			toast.success(`Workspace ${cleanOrgName} has been created.`);
			await goto(resolve('/(app)/copilot'));
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
				} else if (err.code === 'CONFLICT') {
					fieldErrors = {
						organization_slug: 'This workspace slug is already taken—please choose another'
					};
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
	<title>Register Organization Workspace — Citero</title>
</svelte:head>

<AuthSplitShell
	heading="Create a new organization workspace"
	subheading="Register your company workspace along with its initial Admin account to manage SOPs and teams."
>
	{#if formError}
		<div
			role="alert"
			class="mb-5 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
		>
			{formError}
		</div>
	{/if}

	<form onsubmit={handleSubmit} novalidate class="space-y-4">
		<div>
			<label for="reg-org-name" class="block text-sm font-medium text-ink-primary">
				Organization Name
			</label>
			<input
				id="reg-org-name"
				type="text"
				placeholder="Acme Health Clinic"
				value={organizationName}
				oninput={(e) => handleOrgNameInput(e.currentTarget.value)}
				aria-invalid={Boolean(fieldErrors.organization_name)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.organization_name}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.organization_name}</p>
			{/if}
		</div>

		<div>
			<div class="flex items-center justify-between gap-2">
				<label for="reg-org-slug" class="block text-sm font-medium text-ink-primary">
					Workspace Slug
				</label>
				{#if slugManuallyEdited && organizationName.trim()}
					<button
						type="button"
						onclick={resetAutoSlug}
						class="text-xs font-medium text-emerald-brand hover:text-emerald-brand-hover"
					>
						Auto-generate
					</button>
				{/if}
			</div>
			<input
				id="reg-org-slug"
				type="text"
				autocapitalize="none"
				spellcheck="false"
				placeholder="acme-health-clinic"
				value={organizationSlug}
				oninput={(e) => handleSlugInput(e.currentTarget.value)}
				aria-invalid={Boolean(fieldErrors.organization_slug)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
			/>
			<p class="mt-1 text-xs text-ink-muted">
				Used by team members when signing in:
				<span class="font-medium text-ink-secondary">{organizationSlug || 'company-slug'}</span>
			</p>
			{#if fieldErrors.organization_slug}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.organization_slug}</p>
			{/if}
		</div>

		<div>
			<label for="reg-admin-name" class="block text-sm font-medium text-ink-primary">
				Admin Full Name
			</label>
			<input
				id="reg-admin-name"
				type="text"
				autocomplete="name"
				placeholder="Alex Morgan"
				bind:value={adminName}
				aria-invalid={Boolean(fieldErrors.admin_name)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.admin_name}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.admin_name}</p>
			{/if}
		</div>

		<div>
			<label for="reg-email" class="block text-sm font-medium text-ink-primary">
				Admin Work Email
			</label>
			<input
				id="reg-email"
				type="email"
				autocomplete="email"
				placeholder="alex@company.com"
				bind:value={email}
				aria-invalid={Boolean(fieldErrors.email)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-cream-canvas/50 px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:bg-white focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.email}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.email}</p>
			{/if}
		</div>

		<div>
			<label for="reg-password" class="block text-sm font-medium text-ink-primary">Password</label>
			<div class="relative mt-1.5">
				<input
					id="reg-password"
					type={showPassword ? 'text' : 'password'}
					autocomplete="new-password"
					placeholder="Minimum 10 characters"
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

			<div class="mt-2 flex flex-wrap gap-2 text-xs">
				<span
					class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 {passwordCheck.lengthValid
						? 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink'
						: 'border-cream-border bg-cream-surface text-ink-secondary'}"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						class="h-3 w-3"
					>
						<path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" />
					</svg>
					10+ characters
				</span>
				<span
					class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 {passwordCheck.mixValid
						? 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink'
						: 'border-cream-border bg-cream-surface text-ink-secondary'}"
				>
					<svg
						viewBox="0 0 24 24"
						fill="none"
						stroke="currentColor"
						stroke-width="2"
						class="h-3 w-3"
					>
						<path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" />
					</svg>
					Letters + numbers/symbols
				</span>
			</div>

			{#if fieldErrors.password}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.password}</p>
			{/if}
		</div>

		<button
			type="submit"
			disabled={submitting}
			class="mt-2 inline-flex w-full items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2.5 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover disabled:cursor-not-allowed disabled:opacity-55"
		>
			{#if submitting}
				<Spinner size="sm" />
				<span>Creating workspace...</span>
			{:else}
				<span>Create Workspace & Admin Account</span>
			{/if}
		</button>
	</form>

	{#snippet footer()}
		Already have an organization workspace?
		<a
			href={resolve('/login')}
			class="ml-1 font-semibold text-emerald-brand underline decoration-emerald-brand/40 hover:text-emerald-brand-hover"
		>
			Sign in here
		</a>
	{/snippet}
</AuthSplitShell>
