<script lang="ts">
	import { resolve } from '$app/paths';
	import { statusLabel } from '#lib/de.ts';
	import { byStatus, type EntrySummary } from '#lib/entries.ts';

	/** Entries grouped by Status, as cards that open each Entry. */
	let { entries, empty }: { entries: EntrySummary[]; empty: string } = $props();

	let groups = $derived(byStatus(entries));

	/** "Film", "3 von 4 Staffeln", "Alle 3 Staffeln". */
	function coverage(e: EntrySummary): string {
		if (e.movie) {
			return 'Film';
		}
		if (e.seasons === e.titleSeasons) {
			return e.seasons === 1 ? '1 Staffel' : `Alle ${e.seasons} Staffeln`;
		}
		return `${e.seasons} von ${e.titleSeasons} Staffeln`;
	}
</script>

{#if entries.length === 0}
	<p class="empty">{empty}</p>
{/if}

{#each groups as group (group.status)}
	<section>
		<h2>{statusLabel(group.status)} <span class="count">{group.entries.length}</span></h2>
		<ul>
			{#each group.entries as e (e.id)}
				<li>
					<a href={resolve('/entries/[id]', { id: String(e.id) })}>
						{#if e.coverUrl}
							<img src={e.coverUrl} alt="" loading="lazy" />
						{:else}
							<div class="nocover">{e.name.slice(0, 1)}</div>
						{/if}
						<span class="name">{e.name}</span>
						<span class="meta">
							{coverage(e)}{#if e.private}<span class="chip">Privat</span>{/if}
						</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>
{/each}

<style>
	.empty {
		margin: 1rem 0;
		padding: 1.25rem;
		border: 1px dashed var(--line);
		border-radius: var(--radius);
		color: var(--muted);
		text-align: center;
	}
	section {
		margin-bottom: 2rem;
	}
	h2 {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		margin: 0 0 0.9rem;
		font-size: 1.1rem;
	}
	.count {
		padding: 0.05rem 0.5rem;
		border-radius: 999px;
		background: var(--surface-2);
		color: var(--muted);
		font-size: 0.8rem;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(9rem, 1fr));
		gap: 1.25rem 1rem;
	}
	a {
		display: grid;
		gap: 0.25rem;
		color: inherit;
	}
	img,
	.nocover {
		width: 100%;
		aspect-ratio: 2 / 3;
		margin-bottom: 0.35rem;
		object-fit: cover;
		border-radius: var(--radius);
		box-shadow: var(--shadow-sm);
		transition:
			transform 0.2s var(--ease),
			box-shadow 0.2s var(--ease);
	}
	.nocover {
		display: grid;
		place-items: center;
		background: var(--gradient);
		color: rgb(255 255 255 / 0.85);
		font-size: 2.5rem;
		font-weight: 800;
	}
	@media (hover: hover) {
		a:hover img,
		a:hover .nocover {
			transform: translateY(-3px);
			box-shadow: var(--shadow);
		}
		a:hover .name {
			color: var(--accent);
		}
	}
	.name {
		font-weight: 600;
		line-height: 1.3;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.4rem;
		color: var(--muted);
		font-size: 0.85rem;
	}
	@media (max-width: 40rem) {
		ul {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
