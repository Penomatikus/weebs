<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import EntryList from '#lib/EntryList.svelte';
	import InviteBox from '#lib/InviteBox.svelte';
	import { errorMessage } from '#lib/de.ts';
	import { leaveGroup, renameGroup } from '#lib/groups.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let group = $derived(data.group);

	let renaming = $state(false);
	let name = $state('');
	let error = $state('');

	function startRename() {
		name = group.name;
		renaming = true;
	}

	async function rename(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await renameGroup(group.id, name);
			renaming = false;
			await invalidateAll();
		} catch (err) {
			error = errorMessage(err);
		}
	}

	async function leave() {
		const last = group.members === 1;
		const question = last
			? `Du bist das letzte Mitglied. Wenn du gehst, wird „${group.name}“ mit allen Einträgen gelöscht. Trotzdem verlassen?`
			: `„${group.name}“ verlassen? Du kannst nur mit einem neuen Einladungslink zurückkommen.`;
		if (!confirm(question)) {
			return;
		}
		try {
			await leaveGroup(group.id);
			await goto(resolve('/groups'), { invalidateAll: true });
		} catch (err) {
			error = errorMessage(err);
		}
	}
</script>

<svelte:head>
	<title>{group.name} · weebs</title>
</svelte:head>

<header class="head">
	{#if renaming}
		<form onsubmit={rename}>
			<input bind:value={name} maxlength="40" aria-label="Name der Gruppe" required />
			<button class="btn">Speichern</button>
			<button type="button" class="btn btn-ghost" onclick={() => (renaming = false)}>
				Abbrechen
			</button>
		</form>
	{:else}
		<h1>{group.name}</h1>
		<button class="link" onclick={startRename}>Umbenennen</button>
	{/if}
	<ul class="members" aria-label="Mitglieder">
		{#each group.memberList as m (m.username)}
			<li>
				<span class="avatar" aria-hidden="true">
					{m.username.slice(0, 1).toUpperCase()}
				</span>{m.username}
			</li>
		{/each}
	</ul>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</header>

<EntryList
	entries={data.entries}
	empty="Noch keine Einträge. Such einen Anime und füge ihn der Gruppe hinzu."
/>

<section class="card">
	<h2>Jemanden einladen</h2>
	<InviteBox groupId={group.id} label="Einladungslink erstellen" />
</section>

<p class="leave"><button class="link danger" onclick={leave}>Gruppe verlassen</button></p>

<style>
	.head {
		margin: 0.5rem 0 2rem;
	}
	h1 {
		display: inline;
		margin: 0 0.75rem 0 0;
		font-size: 2rem;
		font-weight: 800;
	}
	form {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		max-width: 36rem;
	}
	form input {
		flex: 1 1 12rem;
		min-width: 0;
		padding: 0.55rem 0.8rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface-2);
		font-size: 1.1rem;
	}
	.link {
		padding: 0.25rem 0;
		border: 0;
		background: none;
		color: var(--accent);
		font-weight: 600;
		cursor: pointer;
	}
	.danger {
		color: var(--danger);
	}
	.members {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin: 1rem 0 0;
		padding: 0;
		list-style: none;
	}
	.members li {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		padding: 0.25rem 0.75rem 0.25rem 0.3rem;
		border-radius: 999px;
		background: var(--surface-2);
		font-size: 0.9rem;
		font-weight: 600;
	}
	.avatar {
		display: grid;
		place-items: center;
		width: 1.6rem;
		height: 1.6rem;
		border-radius: 50%;
		background: var(--gradient);
		color: var(--on-accent);
		font-size: 0.75rem;
		font-weight: 700;
	}
	.card {
		margin: 1rem 0 1.25rem;
		padding: 1.25rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface);
	}
	.card h2 {
		margin: 0 0 0.75rem;
		font-size: 1.1rem;
	}
	.error {
		margin: 0.75rem 0 0;
		color: var(--danger);
	}
	.leave {
		margin: 0;
	}
</style>
