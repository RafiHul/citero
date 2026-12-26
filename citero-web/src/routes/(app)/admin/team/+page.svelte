<script lang="ts">
	import { ApiError, listDivisionsApi, listUsersApi } from '#lib/api/index.js';
	import CreateMemberModal from '#lib/components/team/CreateMemberModal.svelte';
	import DivisionsSection from '#lib/components/team/DivisionsSection.svelte';
	import EditMemberModal from '#lib/components/team/EditMemberModal.svelte';
	import Badge from '#lib/components/ui/Badge.svelte';
	import EmptyState from '#lib/components/ui/EmptyState.svelte';
	import { authState } from '#lib/state/auth.svelte.js';
	import type { DivisionItem, UserItem } from '#lib/types/index.js';

	const PAGE_LIMIT = 20;

	let divisions = $state<DivisionItem[]>([]);
	let divisionsLoading = $state(true);

	let users = $state<UserItem[]>([]);
	let usersLoading = $state(true);
	let loadError = $state<string | null>(null);

	let currentPage = $state(1);
	let totalUsers = $state(0);

	let createModalOpen = $state(false);
	let editingMember = $state<UserItem | null>(null);
	let didInitLoad = false;

	const totalPages = $derived(Math.max(1, Math.ceil(totalUsers / PAGE_LIMIT)));
	const rangeStart = $derived(totalUsers === 0 ? 0 : (currentPage - 1) * PAGE_LIMIT + 1);
	const rangeEnd = $derived(Math.min(currentPage * PAGE_LIMIT, totalUsers));

	$effect(() => {
		if (!didInitLoad) {
			didInitLoad = true;
			void loadInitialData();
		}
	});

	async function loadInitialData(): Promise<void> {
		divisionsLoading = true;
		usersLoading = true;
		loadError = null;

		try {
			const [divList, userRes] = await Promise.all([
				listDivisionsApi(),
				listUsersApi(1, PAGE_LIMIT)
			]);
			divisions = [...divList].sort((a, b) => a.name.localeCompare(b.name));
			users = userRes.users;
			currentPage = userRes.meta.page;
			totalUsers = userRes.meta.total;
		} catch (err) {
			if (err instanceof ApiError) {
				loadError = err.message;
			} else {
				loadError = 'Unable to load divisions and team members.';
			}
		} finally {
			divisionsLoading = false;
			usersLoading = false;
		}
	}

	async function loadUsersPage(targetPage: number): Promise<void> {
		if (usersLoading || targetPage < 1 || targetPage > totalPages) {
			return;
		}

		usersLoading = true;
		loadError = null;
		try {
			const res = await listUsersApi(targetPage, PAGE_LIMIT);
			users = res.users;
			currentPage = res.meta.page;
			totalUsers = res.meta.total;
		} catch (err) {
			if (err instanceof ApiError) {
				loadError = err.message;
			} else {
				loadError = 'Unable to load team members.';
			}
		} finally {
			usersLoading = false;
		}
	}

	function handleDivisionCreated(created: DivisionItem): void {
		divisions = [...divisions, created].sort((a, b) => a.name.localeCompare(b.name));
	}

	function handleUserCreated(created: UserItem): void {
		totalUsers += 1;
		if (currentPage === 1) {
			users = [created, ...users].slice(0, PAGE_LIMIT);
		} else {
			void loadUsersPage(1);
		}
	}

	function handleUserUpdated(updated: UserItem): void {
		users = users.map((item) => (item.id === updated.id ? updated : item));
	}
</script>

<svelte:head>
	<title>Team & Divisions — Citero Admin</title>
</svelte:head>

<div class="mx-auto w-full max-w-5xl px-6 py-8 lg:px-10 lg:py-10">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div class="max-w-xl">
			<h1 class="text-2xl font-semibold tracking-tight text-ink-primary">Team & Divisions</h1>
			<p class="mt-1.5 text-sm leading-relaxed text-ink-secondary">
				Organize departments and manage multi-division SOP permissions across your team.
			</p>
		</div>

		<button
			type="button"
			onclick={() => (createModalOpen = true)}
			class="inline-flex items-center justify-center gap-2 rounded-xl bg-emerald-brand px-4 py-2.5 text-sm font-semibold text-cream-canvas transition-colors duration-150 hover:bg-emerald-brand-hover"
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
			<span>Add Member</span>
		</button>
	</header>

	{#if loadError}
		<div
			role="alert"
			class="mt-6 rounded-2xl border border-rose-200 bg-rose-50 p-6 text-sm text-rose-900"
		>
			<p class="font-semibold">Failed to load team directory</p>
			<p class="mt-1 text-rose-800">{loadError}</p>
			<button
				type="button"
				onclick={() => void loadInitialData()}
				class="mt-4 inline-flex items-center gap-2 rounded-xl border border-rose-300 bg-white px-4 py-2 text-xs font-semibold text-rose-900 transition-colors duration-150 hover:bg-rose-100/50"
			>
				Try again
			</button>
		</div>
	{:else}
		<div class="mt-7 space-y-7">
			<DivisionsSection {divisions} loading={divisionsLoading} onCreated={handleDivisionCreated} />

			<section aria-labelledby="members-heading" class="space-y-3">
				<div class="flex items-center justify-between gap-3">
					<div class="flex items-center gap-2.5">
						<h2 id="members-heading" class="text-base font-semibold text-ink-primary">
							Team Members
						</h2>
						{#if !usersLoading}
							<span
								class="rounded-full border border-cream-border bg-cream-surface px-2.5 py-0.5 text-xs font-medium text-ink-secondary tabular-nums"
							>
								{totalUsers}
							</span>
						{/if}
					</div>
				</div>

				{#if usersLoading}
					<div
						aria-label="Loading team members"
						class="divide-y divide-cream-border rounded-2xl border border-cream-border bg-white"
					>
						<div class="h-11 bg-cream-surface/75"></div>
						{#each [1, 2, 3, 4] as row (row)}
							<div class="flex items-center justify-between gap-4 px-5 py-4">
								<div class="space-y-2">
									<div class="h-4 w-36 animate-pulse rounded bg-cream-border"></div>
									<div class="h-3 w-48 animate-pulse rounded bg-cream-surface"></div>
								</div>
								<div class="h-6 w-20 animate-pulse rounded-full bg-cream-surface"></div>
							</div>
						{/each}
					</div>
				{:else if users.length === 0}
					<EmptyState
						title="No team members found"
						description="Add staff or fellow admins to grant access to your organization's SOP Copilot."
					>
						{#snippet action()}
							<button
								type="button"
								onclick={() => (createModalOpen = true)}
								class="inline-flex items-center gap-2 rounded-xl bg-emerald-brand px-4 py-2 text-sm font-semibold text-cream-canvas hover:bg-emerald-brand-hover"
							>
								Add First Member
							</button>
						{/snippet}
					</EmptyState>
				{:else}
					<div class="overflow-hidden rounded-2xl border border-cream-border bg-white">
						<div class="overflow-x-auto">
							<table class="min-w-full divide-y divide-cream-border text-left text-sm">
								<thead class="bg-cream-surface/75 text-xs font-semibold text-ink-secondary">
									<tr>
										<th scope="col" class="px-5 py-3.5">Member</th>
										<th scope="col" class="px-4 py-3.5">Role</th>
										<th scope="col" class="px-4 py-3.5">Assigned Divisions</th>
										<th scope="col" class="px-4 py-3.5">Status</th>
										<th scope="col" class="px-5 py-3.5 text-right">Actions</th>
									</tr>
								</thead>
								<tbody class="divide-y divide-cream-border">
									{#each users as user (user.id)}
										<tr class="transition-colors duration-150 hover:bg-cream-canvas/55">
											<td class="px-5 py-4 align-top">
												<div class="flex items-center gap-2">
													<span class="font-semibold text-ink-primary">{user.name}</span>
													{#if authState.user?.id === user.id}
														<span
															class="rounded-md border border-cream-border bg-cream-surface px-1.5 py-0.5 text-[11px] font-medium text-ink-secondary"
														>
															You
														</span>
													{/if}
												</div>
												<p class="mt-0.5 text-xs text-ink-muted">{user.email}</p>
											</td>

											<td class="px-4 py-4 align-top whitespace-nowrap">
												<Badge variant={user.role === 'admin' ? 'brand' : 'neutral'}>
													{user.role === 'admin' ? 'Admin' : 'Staff'}
												</Badge>
											</td>

											<td class="px-4 py-4 align-top">
												{#if user.divisions.length > 0}
													<div class="flex flex-wrap gap-1.5">
														{#each user.divisions as division (division.id)}
															<Badge variant="neutral">{division.name}</Badge>
														{/each}
													</div>
												{:else}
													<span class="text-xs text-ink-muted">All-staff SOPs only</span>
												{/if}
											</td>

											<td class="px-4 py-4 align-top whitespace-nowrap">
												{#if user.is_active}
													<Badge variant="success">Active</Badge>
												{:else}
													<Badge variant="danger">Inactive</Badge>
												{/if}
											</td>

											<td class="px-5 py-4 text-right align-top whitespace-nowrap">
												<button
													type="button"
													onclick={() => (editingMember = user)}
													class="rounded-lg border border-cream-border-strong/80 bg-cream-canvas px-3 py-1.5 text-xs font-semibold text-ink-primary transition-colors duration-150 hover:bg-cream-surface"
												>
													Edit
												</button>
											</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>

						{#if totalPages > 1}
							<div
								class="flex flex-wrap items-center justify-between gap-3 border-t border-cream-border bg-cream-surface/40 px-5 py-3 text-xs text-ink-secondary"
							>
								<span class="tabular-nums">
									Showing {rangeStart}–{rangeEnd} of {totalUsers} members
								</span>
								<div class="flex items-center gap-2">
									<button
										type="button"
										disabled={currentPage <= 1 || usersLoading}
										onclick={() => void loadUsersPage(currentPage - 1)}
										class="rounded-lg border border-cream-border-strong bg-white px-3 py-1.5 font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-surface disabled:cursor-not-allowed disabled:opacity-45"
									>
										Previous
									</button>
									<span class="px-1 font-medium text-ink-primary tabular-nums">
										Page {currentPage} of {totalPages}
									</span>
									<button
										type="button"
										disabled={currentPage >= totalPages || usersLoading}
										onclick={() => void loadUsersPage(currentPage + 1)}
										class="rounded-lg border border-cream-border-strong bg-white px-3 py-1.5 font-medium text-ink-primary transition-colors duration-150 hover:bg-cream-surface disabled:cursor-not-allowed disabled:opacity-45"
									>
										Next
									</button>
								</div>
							</div>
						{/if}
					</div>
				{/if}
			</section>
		</div>
	{/if}
</div>

<CreateMemberModal
	open={createModalOpen}
	{divisions}
	onClose={() => (createModalOpen = false)}
	onCreated={handleUserCreated}
/>

<EditMemberModal
	member={editingMember}
	{divisions}
	onClose={() => (editingMember = null)}
	onUpdated={handleUserUpdated}
/>
