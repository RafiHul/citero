<script lang="ts">
	import { ApiError, updateUserApi } from '#lib/api/index.js';
	import Modal from '#lib/components/ui/Modal.svelte';
	import Spinner from '#lib/components/ui/Spinner.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import { toast } from '#lib/state/toast.svelte.js';
	import type { DivisionItem, FieldErrors, UserItem, UserRole } from '#lib/types/index.js';

	interface Props {
		member: UserItem | null;
		divisions: DivisionItem[];
		onClose: () => void;
		onUpdated: (user: UserItem) => void;
	}

	let { member, divisions, onClose, onUpdated }: Props = $props();

	let name = $state('');
	let role = $state<UserRole>('staff');
	let isActive = $state(true);
	let selectedDivisionIds = $state<string[]>([]);
	let submitting = $state(false);
	let formError = $state('');
	let fieldErrors = $state<FieldErrors>({});

	const isSelf = $derived(Boolean(member && authState.user?.id === member.id));

	$effect(() => {
		if (member) {
			name = member.name;
			role = member.role;
			isActive = member.is_active;
			selectedDivisionIds = member.divisions.map((d) => d.id);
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
		if (!member || submitting) {
			return;
		}

		formError = '';
		fieldErrors = {};

		const cleanName = name.trim();
		if (!cleanName) {
			fieldErrors = { name: 'Full name is required.' };
			return;
		}
		if (cleanName.length > 150) {
			fieldErrors = { name: 'Full name must be 150 characters or fewer.' };
			return;
		}

		submitting = true;
		try {
			const updated = await updateUserApi(member.id, {
				name: cleanName,
				role: isSelf ? 'admin' : role,
				is_active: isSelf ? true : isActive,
				division_ids: selectedDivisionIds
			});

			if (isSelf) {
				await authState.refreshMe();
			}

			toast.success(`Updated ${updated.name}.`);
			onUpdated(updated);
			onClose();
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.code === 'VALIDATION_ERROR') {
					fieldErrors = err.fieldErrors;
					formError = err.message;
				} else {
					formError = err.message;
				}
			} else {
				formError = 'Network error while updating team member.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<Modal
	open={Boolean(member)}
	title="Edit Team Member"
	description={member ? `Manage role, status, and divisions for ${member.email}.` : undefined}
	busy={submitting}
	maxWidthClass="max-w-lg"
	{onClose}
>
	{#if member}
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
				<label for="edit-member-name" class="block text-sm font-medium text-ink-primary">
					Full Name
				</label>
				<input
					id="edit-member-name"
					type="text"
					maxlength="150"
					bind:value={name}
					aria-invalid={Boolean(fieldErrors.name)}
					class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand"
				/>
				{#if fieldErrors.name}
					<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.name}</p>
				{/if}
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div>
					<label for="edit-member-role" class="block text-sm font-medium text-ink-primary">
						Workspace Role
					</label>
					<select
						id="edit-member-role"
						bind:value={role}
						disabled={isSelf}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand disabled:cursor-not-allowed disabled:bg-cream-surface disabled:text-ink-muted"
					>
						<option value="staff">Staff</option>
						<option value="admin">Admin</option>
					</select>
					{#if fieldErrors.role}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.role}</p>
					{/if}
				</div>

				<div>
					<label for="edit-member-status" class="block text-sm font-medium text-ink-primary">
						Account Status
					</label>
					<select
						id="edit-member-status"
						value={isActive ? 'active' : 'inactive'}
						onchange={(e) => (isActive = e.currentTarget.value === 'active')}
						disabled={isSelf}
						class="mt-1.5 block w-full rounded-xl border border-cream-border-strong bg-white px-3.5 py-2.5 text-sm text-ink-primary focus:border-emerald-brand focus:ring-1 focus:ring-emerald-brand disabled:cursor-not-allowed disabled:bg-cream-surface disabled:text-ink-muted"
					>
						<option value="active">Active — Can sign in</option>
						<option value="inactive">Inactive — Access suspended</option>
					</select>
					{#if fieldErrors.is_active}
						<p class="mt-1 text-xs font-medium text-rose-700">{fieldErrors.is_active}</p>
					{/if}
				</div>
			</div>

			{#if isSelf}
				<p
					class="rounded-xl border border-gold-border bg-gold-tint px-3.5 py-2.5 text-xs leading-relaxed text-gold-ink"
				>
					Role demotion and account deactivation are disabled on your own profile to prevent
					workspace lockout.
				</p>
			{/if}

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
					Assign one or multiple divisions. Unchecking all grants company-wide all-staff SOP access
					only.
				</p>

				{#if divisions.length === 0}
					<p
						class="mt-2 rounded-xl border border-cream-border bg-cream-surface/75 px-3.5 py-2.5 text-xs text-ink-secondary"
					>
						No divisions exist in this workspace yet.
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
						<span>Saving...</span>
					{:else}
						<span>Save Changes</span>
					{/if}
				</button>
			</div>
		</form>
	{/if}
</Modal>
