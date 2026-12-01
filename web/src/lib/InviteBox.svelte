<script lang="ts">
	import { page } from '$app/state';
	import { errorMessage, formatDate } from '#lib/de.ts';
	import { createInvite, inviteUrl } from '#lib/groups.ts';

	/**
	 * Creates an Invite Link to Group `groupId`, or a sign-up link without
	 * one, and offers to copy it.
	 */
	let { groupId, label }: { groupId?: number; label: string } = $props();

	let url = $state('');
	let expires = $state('');
	let error = $state('');
	let copied = $state(false);
	let busy = $state(false);

	async function create() {
		busy = true;
		error = '';
		copied = false;
		try {
			const inv = await createInvite(groupId);
			url = inviteUrl(inv.token, page.url.origin);
			expires = formatDate(inv.expiresAt.slice(0, 10));
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
		} catch {
			copied = false;
		}
	}
</script>

<div class="invite">
	<button class="btn btn-ghost" onclick={create} disabled={busy}>{label}</button>
	{#if url}
		<div class="link">
			<input
				readonly
				value={url}
				aria-label="Einladungslink"
				onfocus={(e) => e.currentTarget.select()}
			/>
			<button class="btn" onclick={copy}>{copied ? 'Kopiert' : 'Kopieren'}</button>
		</div>
		<p class="hint">Gilt einmal, bis zum {expires}. Schick ihn an genau eine Person.</p>
	{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</div>

<style>
	.invite {
		display: grid;
		justify-items: start;
		gap: 0.6rem;
	}
	.link {
		display: flex;
		gap: 0.5rem;
		width: 100%;
		max-width: 36rem;
	}
	input {
		flex: 1;
		min-width: 0;
		padding: 0.55rem 0.8rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface-2);
		font-size: 0.85rem;
	}
	.hint {
		margin: 0;
		color: var(--muted);
		font-size: 0.85rem;
	}
	.error {
		margin: 0;
		color: var(--danger);
	}
</style>
