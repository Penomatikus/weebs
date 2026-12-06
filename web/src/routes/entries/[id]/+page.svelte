<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { episodesLabel, errorMessage, statusLabel } from '#lib/de.ts';
	import {
		changeEntry,
		deleteEntry,
		removeSeason,
		statuses,
		type EntryChange
	} from '#lib/entries.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let entry = $derived(data.entry);
	let isGroup = $derived(entry.groupId !== undefined);
	/** Members change their Group's Entries; Users only their own Personal Entries. */
	let canEdit = $derived(isGroup || entry.owner === data.user?.username);
	let covered = $derived(entry.title.seasons.filter((s) => entry.seasonIds.includes(s.id)));
	let missing = $derived(entry.title.seasons.length - covered.length);

	let error = $state('');
	let busy = $state(false);

	async function change(c: EntryChange) {
		await run(() => changeEntry(entry.id, c));
	}

	async function remove(seasonId: string, name: string) {
		if (confirm(`„${name}“ aus dem Eintrag entfernen?`)) {
			await run(() => removeSeason(entry.id, seasonId));
		}
	}

	async function del() {
		if (!confirm(`Den Eintrag „${entry.name}“ löschen?`)) {
			return;
		}
		busy = true;
		error = '';
		try {
			await deleteEntry(entry.id);
			await goto(
				isGroup ? resolve('/groups/[id]', { id: String(entry.groupId) }) : resolve('/entries'),
				{ invalidateAll: true }
			);
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}

	async function run(action: () => Promise<unknown>) {
		busy = true;
		error = '';
		try {
			await action();
			await invalidateAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>{entry.name} · weebs</title>
</svelte:head>

<header class="head">
	{#if entry.coverUrl}
		<img class="cover" src={entry.coverUrl} alt="" />
	{/if}
	<div class="info">
		<p class="owner">
			{#if isGroup}
				<a href={resolve('/groups/[id]', { id: String(entry.groupId) })}>{entry.groupName}</a>
			{:else if canEdit}
				<a href={resolve('/entries')}>Meine Liste</a>
			{:else}
				Liste von {entry.owner}
			{/if}
		</p>
		<h1>{entry.name}</h1>
		<a class="titlelink" href={resolve('/titles/[id]', { id: entry.titleId })}>Zur Titelseite</a>
	</div>
</header>

<section class="card">
	<h2>Status</h2>
	<div class="statuses" role="group" aria-label="Status">
		{#each statuses as s (s)}
			<button
				class="status"
				class:active={entry.status === s}
				aria-pressed={entry.status === s}
				disabled={!canEdit || busy}
				onclick={() => change({ status: s })}
			>
				{statusLabel(s)}
			</button>
		{/each}
	</div>

	{#if isGroup && !entry.movie}
		<label class="toggle">
			<input
				type="checkbox"
				checked={entry.hiddenScores}
				disabled={!canEdit || busy || entry.status !== 'planning'}
				onchange={(e) => change({ hiddenScores: e.currentTarget.checked })}
			/>
			<span>
				<strong>Verdeckte Bewertungen</strong>
				Mitglieder sehen die Bewertungen der anderen erst, wenn sie aufgedeckt werden.
				{#if entry.status !== 'planning'}Nur änderbar, solange der Eintrag geplant ist.{/if}
			</span>
		</label>
	{/if}
	{#if !isGroup && canEdit}
		<label class="toggle">
			<input
				type="checkbox"
				checked={entry.private}
				disabled={busy}
				onchange={(e) => change({ private: e.currentTarget.checked })}
			/>
			<span>
				<strong>Privat</strong>
				Deine Gruppen sehen diesen Eintrag nicht.
			</span>
		</label>
	{/if}
</section>

{#if !entry.movie}
	<section class="card">
		<h2>Staffeln in diesem Eintrag</h2>
		<ul class="seasons">
			{#each covered as s, i (s.id)}
				<li>
					<span class="num">{entry.title.seasons.indexOf(s) + 1}</span>
					<span class="sname">{s.name}</span>
					<span class="eps">{episodesLabel(s.episodes.length)}</span>
					{#if canEdit && covered.length > 1}
						<button class="link danger" disabled={busy} onclick={() => remove(s.id, s.name)}>
							Entfernen<span class="sr-only"> ({i + 1})</span>
						</button>
					{/if}
				</li>
			{/each}
		</ul>
		{#if missing > 0 && canEdit}
			<p class="hint">
				{missing === 1 ? 'Eine Staffel fehlt' : `${missing} Staffeln fehlen`}. Hinzufügen kannst du
				sie auf der <a href={resolve('/titles/[id]', { id: entry.titleId })}>Titelseite</a>.
			</p>
		{/if}
	</section>
{/if}

{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if canEdit}
	<p class="delete">
		{#if !isGroup || entry.status === 'planning'}
			<button class="link danger" disabled={busy} onclick={del}>Eintrag löschen</button>
		{:else}
			<span class="hint">
				Ein Gruppeneintrag kann nur gelöscht werden, solange er geplant ist. Ihr könnt ihn
				abbrechen.
			</span>
		{/if}
	</p>
{/if}

<style>
	.head {
		display: flex;
		gap: 1.25rem;
		align-items: flex-end;
		margin: 0.5rem 0 1.5rem;
	}
	.cover {
		width: 7rem;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		border-radius: var(--radius);
		box-shadow: var(--shadow);
	}
	.info {
		display: grid;
		gap: 0.35rem;
		min-width: 0;
	}
	.owner {
		margin: 0;
		color: var(--muted);
		font-size: 0.85rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	h1 {
		margin: 0;
		font-size: clamp(1.5rem, 4vw, 2.2rem);
		font-weight: 800;
	}
	.titlelink {
		font-weight: 600;
	}
	.card {
		margin-bottom: 1.25rem;
		padding: 1.25rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface);
	}
	.card h2 {
		margin: 0 0 0.9rem;
		font-size: 1.05rem;
	}
	.statuses {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
	}
	.status {
		min-height: 2.5rem;
		padding: 0.4rem 0.9rem;
		border: 1px solid var(--line);
		border-radius: 999px;
		background: var(--surface);
		color: var(--fg);
		font-weight: 600;
		cursor: pointer;
	}
	.status.active {
		border-color: transparent;
		background: var(--gradient);
		color: var(--on-accent);
	}
	.status:disabled:not(.active) {
		color: var(--muted);
		cursor: default;
	}
	.toggle {
		display: flex;
		gap: 0.75rem;
		align-items: flex-start;
		margin-top: 1.1rem;
		color: var(--muted);
		font-size: 0.9rem;
	}
	.toggle input {
		width: 1.2rem;
		height: 1.2rem;
		margin-top: 0.15rem;
		accent-color: var(--accent);
	}
	.toggle strong {
		display: block;
		color: var(--fg);
	}
	.seasons {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.4rem;
	}
	.seasons li {
		display: grid;
		grid-template-columns: 2rem 1fr auto auto;
		align-items: center;
		gap: 0.75rem;
		padding: 0.5rem 0.6rem;
		border-radius: var(--radius-sm);
		background: var(--surface-2);
	}
	.num {
		color: var(--accent);
		font-weight: 800;
		text-align: center;
	}
	.sname {
		font-weight: 600;
		min-width: 0;
	}
	.eps {
		color: var(--muted);
		font-size: 0.85rem;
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
	.hint {
		margin: 0.75rem 0 0;
		color: var(--muted);
		font-size: 0.9rem;
	}
	.error {
		color: var(--danger);
	}
	.delete {
		margin: 0.5rem 0 0;
	}
	@media (max-width: 40rem) {
		.seasons li {
			grid-template-columns: 1.5rem 1fr auto;
		}
		.eps {
			display: none;
		}
	}
</style>
