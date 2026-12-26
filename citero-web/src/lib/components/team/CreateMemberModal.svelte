<script lang="ts">
	import { ApiError, createUserApi } from '#lib/api/index.js';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { DivisionItem, FieldErrors, UserItem, UserRole } from '#lib/types/index.js';
	import { evaluatePasswordRules } from '#lib/utils/password.js';

	interface Props {
		open: boolean;
		divisions: DivisionItem[];
		onClose: () => void;
		onCreated: (user: UserItem) => void;
	}

	let { open, divisions, onClose, onCreated }: Props = $props();

	let name = $state('');
	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let role = $state<UserRole>('staff');
	let selectedDivisionIds = $state<string[]>([]);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});

	const passwordCheck = $derived(evaluatePasswordRules(password));

	$effect(() => {
		if (open) {
			name = '';
			email = '';
			password = '';
			showPassword = false;
			role = 'staff';
			selectedDivisionIds = [];
			formError = '';
			fieldErrors = {};
		}
	});

	function toggleDivision(divisionId: string): void {
		if (selectedDivisionIds.includes(divisionId)) {
			selectedDivisionIds = selectedDivisionIds.filter((id) => id !== divisionId);
		} else {
			selectedDivisionIds = [...selectedDivisionIds, divisionId];
		}
	}

	async function handleSubmit(event: SubmitEvent): Promise<void> {
		event.preventDefault();
		if (submitting) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const cleanName = name.trim();
		const cleanEmail = email.trim().toLowerCase();
		const localErrors: FieldErrors = {};

		if (!cleanName) {
			localErrors.name = 'Full name is required.';
		} else if (cleanName.length > 150) {
			localErrors.name = 'Full name must be 150 characters or fewer.';
		}

		if (!cleanEmail || !cleanEmail.includes('@')) {
			localErrors.email = 'Enter a valid work email address.';
		}

		if (!passwordCheck.isValid) {
			localErrors.password =
				'Password must be at least 10 characters with letters and numbers or symbols.';
		}

		if (Object.keys(localErrors).length > 0) {
			fieldErrors = localErrors;
			return;
		}

		submitting = true;
		try {
			const created = await createUserApi({
				name: cleanName,
				email: cleanEmail,
				password,
				role,
				division_ids: selectedDivisionIds
			});
			toast.success(`${created.name} has been added to the workspace.`);
			onCreated(created);
			onClose();
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
				} else if (err.code === 'CONFLICT') {
					fieldErrors = {
						email: 'This email address is already registered in your organization.'
					};
					formError = err.message;
				} else {
					formError = err.message;
				}
			} else {
				formError = 'Network error while creating team member.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<Modal
	{open}
	title="Add Team Member"
	description="Create an account and assign one or more divisions for SOP access."
	busy={submitting}
	maxWidthClass="max-w-lg"
	{onClose}
>
	{#if formError}
		<div
			role="alert"
			class="mb-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-900"
		>
			{formError}
		</div>
	{/if}

	<form onsubmit={handleSubmit} novalidate class="space-y-4">
		<div>
			<label for="create-member-name" class="block text-sm font-medium text-ink-primary">
				Full Name
			</label>
			<input
				id="create-member-name"
				type="text"
				maxlength="150"
				placeholder="Jordan Lee"
				bind:value={name}
				aria-invalid={Boolean(fieldErrors.name)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.name}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.name}</p>
			{/if}
		</div>

		<div>
			<label for="create-member-email" class="block text-sm font-medium text-ink-primary">
				Work Email
			</label>
			<input
				id="create-member-email"
				type="email"
				autocomplete="off"
				placeholder="jordan@company.com"
				bind:value={email}
				aria-invalid={Boolean(fieldErrors.email)}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
			/>
			{#if fieldErrors.email}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.email}</p>
			{/if}
		</div>

		<div>
			<label for="create-member-password" class="block text-sm font-medium text-ink-primary">
				Initial Password
			</label>
			<div class="relative mt-1.5">
				<input
					id="create-member-password"
					type={showPassword ? 'text' : 'password'}
					autocomplete="new-password"
					placeholder="Minimum 10 characters"
					bind:value={password}
					aria-invalid={Boolean(fieldErrors.password)}
					class="block w-full rounded-xl border border-cream-border-strong bg-white py-2.5 pr-11 pl-3.5 text-sm text-ink-primary placeholder:text-ink-muted focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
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
					10+ characters
				</span>
				<span
					class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 {passwordCheck.mixValid
						? 'border-emerald-brand/30 bg-emerald-tint text-emerald-ink'
						: 'border-cream-border bg-cream-surface text-ink-secondary'}"
				>
					Letters + numbers/symbols
				</span>
			</div>

			{#if fieldErrors.password}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.password}</p>
			{/if}
		</div>

		<div>
			<label for="create-member-role" class="block text-sm font-medium text-ink-primary">
				Workspace Role
			</label>
			<select
				id="create-member-role"
				bind:value={role}
				class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
			>
				<option value="staff">
					Staff — Ask Copilot across assigned divisions & all-staff SOPs
				</option>
				<option value="admin">
					Admin — Manage SOPs, team, LLM settings, and manager-only docs
				</option>
			</select>
			{#if fieldErrors.role}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.role}</p>
			{/if}
		</div>

		<fieldset>
			<div class="flex items-center justify-between gap-2">
				<legend class="text-sm font-medium text-ink-primary">Assigned Divisions</legend>
				{#if selectedDivisionIds.length > 0}
					<button
						type="button"
						onclick={() => (selectedDivisionIds = [])}
						class="text-xs font-medium text-emerald-brand hover:text-emerald-brand-hover"
					>
						Clear ({selectedDivisionIds.length})
					</button>
				{/if}
			</div>
			<p class="mt-0.5 text-xs text-ink-muted">
				Select all departments this member belongs to. Leave unchecked for all-staff SOP access
				only.
			</p>

			{#if divisions.length === 0}
				<p
					class="mt-2 rounded-xl border border-cream-border bg-cream-surface/75 px-3.5 py-2.5 text-xs text-ink-secondary"
				>
					No divisions exist yet. You can create divisions on the Team page and assign them later.
				</p>
			{:else}
				<div
					class="mt-2 max-h-44 divide-y divide-cream-border overflow-y-auto rounded-xl border border-cream-border-strong bg-white"
				>
					{#each divisions as division (division.id)}
						<label
							class="flex cursor-pointer items-center gap-3 px-3.5 py-2.5 text-sm text-ink-primary transition-colors duration-150 hover:bg-cream-surface/60"
						>
							<input
								type="checkbox"
								checked={selectedDivisionIds.includes(division.id)}
								onchange={() => toggleDivision(division.id)}
								class="h-4 w-4 rounded border-cream-border-strong text-emerald-brand focus:ring-emerald-brand"
							/>
							<span class="font-medium">{division.name}</span>
						</label>
					{/each}
				</div>
			{/if}

			{#if fieldErrors.division_ids}
				<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.division_ids}</p>
			{/if}
		</fieldset>

		<div class="flex items-center justify-end gap-2.5 border-t border-cream-border pt-4">
			<button
				type="button"
				disabled={submitting}
				onclick={onClose}
				class="rounded-xl border border-cream-border-strong bg-cream-surface px-4 py-2 text-sm font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-border/60 disabled:opacity-50"
			>
				Cancel
			</button>
			<button
				type="submit"
				disabled={submitting}
				class="inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover disabled:cursor-not-allowed disabled:opacity-55"
			>
				{#if submitting}
					<Spinner size="sm" />
					<span>Creating...</span>
				{:else}
					<span>Create Member</span>
				{/if}
			</button>
		</div>
	</form>
</Modal>
