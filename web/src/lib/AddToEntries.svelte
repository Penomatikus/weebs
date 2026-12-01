<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { errorMessage } from '#lib/de.ts';
	import { addToEntries, type EntrySummary, type Selection } from '#lib/entries.ts';
	import type { Group } from '#lib/groups.ts';
	import type { Title } from '#lib/titles.ts';

	/**
	 * Adds the Title, some of its Seasons or Related Titles to the User's or a
	 * Group's Entries, and shows where it already is.
	 */
	let { title, groups, entries }: { title: Title; groups: Group[]; entries: EntrySummary[] } =
		$props();

	/** 0 for Meine Liste, else a Group's id. */
	let target = $state(0);
	let wholeTitle = $state(false);
	let seasons: string[] = $state([]);
	let related: string[] = $state([]);
	let message = $state('');
	let error = $state('');
	let busy = $state(false);

	let anything = $derived(wholeTitle || seasons.length > 0 || related.length > 0);

	/** "Meine Liste" or the Group's name, for Entry e. */
	function owner(e: EntrySummary): string {
		return e.groupName ?? 'Meine Liste';
	}

	/** "2 von 3 Staffeln" for e, or "Film". */
	function coverage(e: EntrySummary): string {
		return e.movie ? 'Film' : `${e.seasons} von ${e.titleSeasons} Staffeln`;
	}

	async function add(sel: Selection) {
		busy = true;
		message = '';
		error = '';
		try {
			const added = await addToEntries(title.id, sel, target || undefined);
			const where = target ? groups.find((g) => g.id === target)?.name : 'Meine Liste';
			message =
				added.length === 1
					? `Zu „${where}“ hinzugefügt.`
					: `${added.length} Einträge in „${where}“ hinzugefügt.`;
			wholeTitle = false;
			seasons = [];
			related = [];
			await invalidateAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}

	function addSelection() {
		void add({ allSeasons: wholeTitle, seasons, related });
	}
</script>

<section class="add">
	<h2>Hinzufügen</h2>
	{#if entries.length > 0}
		<p class="where">
			Schon in:
			{#each entries as e, i (e.id)}
				{#if i > 0},
				{/if}<a href={resolve('/entries/[id]', { id: String(e.id) })}>{owner(e)}</a>
				<span class="muted">({coverage(e)})</span>
			{/each}
		</p>
	{/if}

	<label class="target">
		<span>Zu</span>
		<select bind:value={target}>
			<option value={0}>Meine Liste</option>
			{#each groups as g (g.id)}
				<option value={g.id}>{g.name}</option>
			{/each}
		</select>
	</label>

	{#if !title.movie || title.related.length > 0}
		<div class="quick">
			{#if !title.movie}
				<button class="btn btn-ghost" disabled={busy} onclick={() => add({ allSeasons: true })}>
					Alle Staffeln
				</button>
			{/if}
			{#if title.related.length > 0}
				<button
					class="btn btn-ghost"
					disabled={busy}
					onclick={() => add({ allSeasons: true, allRelated: true })}
				>
					Alles, mit verwandten Titeln
				</button>
			{/if}
		</div>
	{/if}

	<div class="choices">
		{#if title.movie}
			<label class="choice"><input type="checkbox" bind:checked={wholeTitle} /> Den Film</label>
		{:else}
			<fieldset>
				<legend>Staffeln</legend>
				{#each title.seasons as s, i (s.id)}
					<label class="choice">
						<input type="checkbox" value={s.id} bind:group={seasons} />
						<span><span class="num">{i + 1}</span> {s.name}</span>
					</label>
				{/each}
			</fieldset>
		{/if}
		{#if title.related.length > 0}
			<fieldset>
				<legend>Verwandte Titel <span class="muted">(je ein eigener Eintrag)</span></legend>
				{#each title.related as r (r.id)}
					<label class="choice">
						<input type="checkbox" value={r.id} bind:group={related} />
						<span>{r.name} <span class="muted">{r.movie ? 'Film' : 'Serie'}</span></span>
					</label>
				{/each}
			</fieldset>
		{/if}
	</div>

	<button class="btn" disabled={busy || !anything} onclick={addSelection}>
		{busy ? 'Wird hinzugefügt …' : 'Auswahl hinzufügen'}
	</button>
	{#if message}<p class="ok" role="status">{message}</p>{/if}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.add {
		display: grid;
		justify-items: start;
		gap: 0.9rem;
		margin-bottom: 2.5rem;
		padding: 1.25rem;
		border: 1px solid var(--line);
		border-radius: var(--radius);
		background: var(--surface);
		box-shadow: var(--shadow-sm);
	}
	h2 {
		margin: 0;
		font-size: 1.2rem;
	}
	.where {
		margin: 0;
	}
	.muted {
		color: var(--muted);
		font-size: 0.85rem;
	}
	.target {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		font-weight: 600;
	}
	select {
		min-height: 2.5rem;
		padding: 0.4rem 0.75rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface-2);
		font-size: 0.95rem;
	}
	.quick {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.choices {
		display: grid;
		gap: 0.75rem;
		width: 100%;
	}
	fieldset {
		display: grid;
		gap: 0.25rem;
		margin: 0;
		padding: 0;
		border: 0;
	}
	legend {
		margin-bottom: 0.35rem;
		font-weight: 700;
	}
	.choice {
		display: flex;
		align-items: center;
		gap: 0.6rem;
		min-height: 2.25rem;
		cursor: pointer;
	}
	.choice input {
		width: 1.15rem;
		height: 1.15rem;
		accent-color: var(--accent);
	}
	.num {
		color: var(--accent);
		font-weight: 800;
	}
	.ok {
		margin: 0;
		color: var(--accent);
		font-weight: 600;
	}
	.error {
		margin: 0;
		color: var(--danger);
	}
</style>
