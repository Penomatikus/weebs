<script lang="ts">
	import { onMount } from 'svelte';
	import { getShowcase, showcaseColumns } from '#lib/titles.ts';

	/** Columns of the wall; the outer ones are cut off on narrow screens. */
	const columnCount = 8;
	/** Covers per column, so one pass is taller than the screen. */
	const perColumn = 6;

	let columns: string[][] = $state([]);

	// The wall is decoration: when the Catalogue is down there is simply none.
	onMount(() => {
		getShowcase().then(
			(covers) => (columns = showcaseColumns(covers, columnCount, perColumn)),
			() => {}
		);
	});

	function shown(event: Event) {
		(event.currentTarget as HTMLImageElement).classList.add('shown');
	}
</script>

{#if columns.length > 0}
	<div class="wall" aria-hidden="true">
		<div class="columns">
			{#each columns as covers, i (i)}
				<!-- Each column holds its covers twice and slides by one copy, so the loop is seamless. -->
				<div class="column" style:--duration="{110 + (i % 3) * 25}s" class:down={i % 2 === 1}>
					{#each [...covers, ...covers] as cover, j (j)}
						<img src={cover} alt="" loading="lazy" decoding="async" onload={shown} />
					{/each}
				</div>
			{/each}
		</div>
	</div>
{/if}

<style>
	.wall {
		position: fixed;
		inset: 0;
		z-index: -1;
		overflow: hidden;
		pointer-events: none;
		animation: appear 1.5s var(--ease) both;
	}
	@keyframes appear {
		from {
			opacity: 0;
		}
	}
	/* Fades the wall out towards the middle, where the heading and search are,
	   and towards the bottom of the screen. */
	.wall::after {
		content: '';
		position: absolute;
		inset: 0;
		background:
			radial-gradient(ellipse 55% 45% at 50% 35%, var(--bg) 20%, transparent 100%),
			linear-gradient(to bottom, transparent 55%, var(--bg) 100%);
	}
	.columns {
		display: flex;
		justify-content: center;
		gap: 1rem;
		opacity: var(--wall-opacity, 0.24);
		filter: saturate(0.85);
	}
	.column {
		flex: none;
		display: flex;
		flex-direction: column;
		gap: 1rem;
		width: 10rem;
		animation: slide var(--duration) linear infinite;
		will-change: transform;
	}
	.column.down {
		animation-direction: reverse;
	}
	/* One copy of the covers plus one gap, so the second copy lands exactly where the first began. */
	@keyframes slide {
		to {
			transform: translateY(calc(-50% - 0.5rem));
		}
	}
	img {
		width: 100%;
		aspect-ratio: 2 / 3;
		object-fit: cover;
		border-radius: var(--radius);
		background: var(--surface-2);
		opacity: 0;
		transition: opacity 0.8s var(--ease);
	}
	img:global(.shown) {
		opacity: 1;
	}
	@media (prefers-color-scheme: light) {
		.columns {
			--wall-opacity: 0.2;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.column {
			animation: none;
		}
	}
</style>
