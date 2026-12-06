<script lang="ts">
	import { tick } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { errorMessage } from '#lib/de.ts';
	import { addToEntries, listsWith, type TitleEntry } from '#lib/entries.ts';
	import type { Group } from '#lib/groups.ts';
	import type { Title } from '#lib/titles.ts';

	/**
	 * A button that opens a dialog for adding the Title, some of its Seasons or
	 * Related Titles to the User's or a Group's Entries. The User ticks what to
	 * add, seeing which lists already have it, and then picks the list.
	 */
	let { title, groups, entries }: { title: Title; groups: Group[]; entries: TitleEntry[] } =
		$props();

	/** Ticking what to add, or picking the list to add it to. */
	let step: 'select' | 'target' = $state('select');
	let wholeTitle = $state(false);
	let seasons: string[] = $state([]);
	let related: string[] = $state([]);
	let message = $state('');
	let error = $state('');
	let busy = $state(false);

	let dialog: HTMLDialogElement | undefined = $state();
	let targets: HTMLElement | undefined = $state();

	let count = $derived((wholeTitle ? 1 : 0) + seasons.length + related.length);
	/** The Entries for the Title itself, not its Related Titles. */
	let here = $derived(entries.filter((e) => e.titleId === title.id));

	function open() {
		message = '';
		error = '';
		step = 'select';
		dialog?.showModal();
	}

	/** Closes the dialog when the click lands on its backdrop, not its content. */
	function closeOnBackdrop(event: MouseEvent) {
		if (event.target === dialog) {
			dialog.close();
		}
	}

	/** "2 von 3 Staffeln" for e, or "Film". */
	function coverage(e: TitleEntry): string {
		return e.movie ? 'Film' : `${e.seasons} von ${e.titleSeasons} Staffeln`;
	}

	/** Ticks every Season, or the Movie. */
	function tickSeasons() {
		if (title.movie) {
			wholeTitle = true;
		} else {
			seasons = title.seasons.map((s) => s.id);
		}
	}

	/** Ticks every Season (or the Movie) and every Related Title. */
	function tickEverything() {
		tickSeasons();
		related = title.related.map((r) => r.id);
	}

	async function chooseTarget() {
		message = '';
		error = '';
		step = 'target';
		await tick();
		targets?.querySelector('button')?.focus();
	}

	/** How many of the ticked things the list of Group groupId (0: Meine Liste) already has. */
	function alreadyIn(groupId: number): number {
		const list = entries.filter((e) => (e.groupId ?? 0) === groupId);
		const own = list.find((e) => e.titleId === title.id);
		return (
			(wholeTitle && own ? 1 : 0) +
			seasons.filter((id) => own?.seasonIds.includes(id)).length +
			related.filter((id) => list.some((e) => e.titleId === id)).length
		);
	}

	/** Adds what is ticked to the list of Group groupId, or Meine Liste for 0. */
	async function addTo(groupId: number, name: string) {
		busy = true;
		error = '';
		try {
			const added = await addToEntries(
				title.id,
				{ allSeasons: wholeTitle, seasons, related },
				groupId || undefined
			);
			message =
				added.length === 1
					? `Zu „${name}“ hinzugefügt.`
					: `${added.length} Einträge in „${name}“ hinzugefügt.`;
			wholeTitle = false;
			seasons = [];
			related = [];
			step = 'select';
			await invalidateAll();
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

{#snippet marks(lists: string[])}
	{#if lists.length > 0}
		<span class="marks">
			{#each lists as list (list)}
				<span class="mark">
					<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5" /></svg>
					<span class="sr-only">schon in</span>
					{list}
				</span>
			{/each}
		</span>
	{/if}
{/snippet}

{#snippet target(groupId: number, name: string)}
	{@const there = alreadyIn(groupId)}
	<button class="target" disabled={busy} onclick={() => addTo(groupId, name)}>
		<span class="target-name">{name}</span>
		{#if there > 0}
			<span class="muted">
				{there === count ? 'Hat schon alles davon' : `Hat schon ${there} davon`}
			</span>
		{/if}
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6" /></svg>
	</button>
{/snippet}

<button class="btn open" onclick={open}>
	<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
	Hinzufügen
</button>

<!-- A click on the backdrop closes the dialog, as does Esc. -->
<dialog
	bind:this={dialog}
	aria-labelledby="add-heading"
	onclick={closeOnBackdrop}
	onclose={() => (step = 'select')}
>
	<div class="head">
		{#if step === 'target'}
			<button class="icon" aria-label="Zurück" onclick={() => (step = 'select')}>
				<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m15 6-6 6 6 6" /></svg>
			</button>
		{/if}
		<h2 id="add-heading">{step === 'select' ? 'Hinzufügen' : 'Zu welcher Liste?'}</h2>
		<button class="icon" aria-label="Schließen" onclick={() => dialog?.close()}>
			<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
		</button>
	</div>

	{#if step === 'select'}
		<div class="add">
			{#if here.length > 0}
				<p class="where">
					Schon in:
					{#each here as e (e.id)}
						<span class="place">
							<a href={resolve('/entries/[id]', { id: String(e.id) })}>
								{e.groupName ?? 'Meine Liste'}
							</a>
							<span class="muted">({coverage(e)})</span>
						</span>
					{/each}
				</p>
			{/if}

			<div class="quick">
				{#if !title.movie}
					<button class="btn btn-ghost" onclick={tickSeasons}>Alle Staffeln</button>
				{/if}
				{#if title.related.length > 0}
					<button class="btn btn-ghost" onclick={tickEverything}>
						Alles, mit verwandten Titeln
					</button>
				{/if}
			</div>

			<div class="choices">
				{#if title.movie}
					<label class="choice">
						<input type="checkbox" bind:checked={wholeTitle} />
						<span class="label">
							<span class="text">
								<span>Den Film</span>{@render marks(listsWith(entries, title.id))}
							</span>
						</span>
					</label>
				{:else}
					<fieldset>
						<legend>Staffeln</legend>
						{#each title.seasons as s, i (s.id)}
							<label class="choice">
								<input type="checkbox" value={s.id} bind:group={seasons} />
								<span class="label">
									<span class="num">{i + 1}</span>
									<span class="text">
										<span>{s.name}</span>{@render marks(listsWith(entries, title.id, s.id))}
									</span>
								</span>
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
								<span class="label">
									<span class="text">
										<span>{r.name} <span class="muted">{r.movie ? 'Film' : 'Serie'}</span></span>
										{@render marks(listsWith(entries, r.id))}
									</span>
								</span>
							</label>
						{/each}
					</fieldset>
				{/if}
			</div>
		</div>
		<div class="foot">
			<button class="btn" disabled={count === 0} onclick={chooseTarget}>
				Auswahl hinzufügen zu …
			</button>
			{#if count > 0}<span class="muted">{count} ausgewählt</span>{/if}
			{#if message}<p class="ok" role="status">{message}</p>{/if}
		</div>
	{:else}
		<div class="add" bind:this={targets}>
			<p class="muted">{count} ausgewählt. Wohin damit?</p>
			<div class="targets">
				{@render target(0, 'Meine Liste')}
				{#each groups as g (g.id)}
					{@render target(g.id, g.name)}
				{/each}
			</div>
		</div>
		{#if busy || error}
			<div class="foot">
				{#if busy}<p class="muted" role="status">Wird hinzugefügt …</p>{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
			</div>
		{/if}
	{/if}
</dialog>

<style>
	.open svg,
	.icon svg,
	.target svg,
	.mark svg {
		flex: none;
		width: 1.15rem;
		height: 1.15rem;
		fill: none;
		stroke: currentColor;
		stroke-width: 2.5;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	dialog {
		width: min(32rem, calc(100% - 2rem));
		max-height: min(85dvh, 48rem);
		padding: 0;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		background: var(--surface);
		color: var(--fg);
		box-shadow: var(--shadow-lg);
		/* Not centred like the header it sits in on phones. */
		text-align: left;
	}
	dialog[open] {
		display: flex;
		flex-direction: column;
		animation: pop 0.2s var(--ease);
	}
	dialog::backdrop {
		background: rgb(10 10 16 / 0.5);
		backdrop-filter: blur(4px);
		-webkit-backdrop-filter: blur(4px);
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(12px) scale(0.98);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		dialog[open] {
			animation: none;
		}
	}
	/* The page behind an open dialog stays where it is. */
	:global(html:has(dialog[open])) {
		overflow: hidden;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 1rem 1rem 0.75rem 1.25rem;
		border-bottom: 1px solid var(--line);
	}
	/* With a back button the heading moves in a little less. */
	.head:has(.icon + h2) {
		padding-left: 0.5rem;
	}
	h2 {
		flex: 1;
		margin: 0;
		font-size: 1.2rem;
	}
	.icon {
		flex: none;
		display: grid;
		place-items: center;
		width: 2.5rem;
		height: 2.5rem;
		border: 0;
		border-radius: 999px;
		background: transparent;
		color: var(--muted);
		cursor: pointer;
	}
	@media (hover: hover) {
		.icon:hover {
			background: var(--surface-2);
			color: var(--fg);
		}
	}
	.add {
		display: grid;
		justify-items: start;
		gap: 0.9rem;
		padding: 1.25rem;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	/* Stays in view however long the list of Seasons is. */
	.foot {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 1rem;
		padding: 0.9rem 1.25rem;
		border-top: 1px solid var(--line);
	}
	.where {
		margin: 0;
	}
	.place + .place::before {
		content: ', ';
	}
	.muted {
		color: var(--muted);
		font-size: 0.85rem;
	}
	.add > .muted {
		margin: 0;
	}
	/* The lists to add to, one row each, as easy to tap as the choices. */
	.targets {
		display: grid;
		gap: 0.5rem;
		width: 100%;
	}
	.target {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: center;
		column-gap: 0.75rem;
		min-height: 3.5rem;
		padding: 0.7rem 0.85rem 0.7rem 1rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface);
		color: var(--fg);
		font: inherit;
		text-align: left;
		cursor: pointer;
		transition:
			background-color 0.15s,
			border-color 0.15s;
	}
	@media (hover: hover) {
		.target:hover {
			border-color: var(--accent);
			background: var(--accent-soft);
		}
	}
	.target:disabled {
		opacity: 0.6;
		cursor: progress;
	}
	.target-name {
		font-weight: 650;
	}
	.target .muted {
		grid-column: 1;
		grid-row: 2;
	}
	.target svg {
		grid-column: 2;
		grid-row: 1 / span 2;
		color: var(--muted);
	}
	/* The lists a Season or Related Title is already in. */
	.text {
		display: grid;
		gap: 0.35rem;
		min-width: 0;
	}
	.marks {
		display: flex;
		flex-wrap: wrap;
		gap: 0.3rem;
	}
	.mark {
		display: inline-flex;
		align-items: center;
		gap: 0.2rem;
		padding: 0.1rem 0.5rem 0.1rem 0.35rem;
		border-radius: 999px;
		background: var(--accent-soft);
		color: var(--accent);
		font-size: 0.75rem;
		font-weight: 650;
		line-height: 1.4;
	}
	.mark svg {
		width: 0.85rem;
		height: 0.85rem;
		stroke-width: 3;
	}
	.quick {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.choices {
		display: grid;
		gap: 1.1rem;
		width: 100%;
	}
	fieldset {
		display: grid;
		gap: 0.5rem;
		margin: 0;
		padding: 0;
		border: 0;
	}
	legend {
		margin-bottom: 0.5rem;
		font-weight: 700;
	}
	/* Each choice is a row of its own, big enough and far enough from the
	   next to tap with a thumb; a ticked one is tinted. The checkbox sits
	   beside the first line of a name that wraps, and the wrapped lines go
	   under the name, not under the Season's number. */
	.choice {
		display: flex;
		align-items: flex-start;
		gap: 0.75rem;
		min-height: 3rem;
		padding: 0.7rem 0.85rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface);
		font-size: 0.95rem;
		line-height: 1.4;
		cursor: pointer;
		transition:
			background-color 0.15s,
			border-color 0.15s;
	}
	@media (hover: hover) {
		.choice:hover {
			background: var(--surface-2);
		}
	}
	.choice:has(input:checked) {
		border-color: var(--accent);
		background: var(--accent-soft);
	}
	.choice input {
		flex: none;
		width: 1.3rem;
		height: 1.3rem;
		/* Centres the box on the first line. */
		margin: calc((1.4em - 1.3rem) / 2) 0 0;
		accent-color: var(--accent);
	}
	.label {
		display: flex;
		gap: 0.4rem;
		min-width: 0;
	}
	.num {
		flex: none;
		min-width: 1ch;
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
