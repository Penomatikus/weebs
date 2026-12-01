<script lang="ts">
	import { onMount } from 'svelte';
	import {
		getShowcase,
		showcaseColumns,
		slideSeconds,
		wallLayout,
		wallMax
	} from '#lib/showcase.ts';

	let covers: string[] = $state([]);
	/** The wall's own size, which is the window's up to wallMax. */
	let width = $state(0);
	let height = $state(0);
	let windowWidth = $state(0);
	let windowHeight = $state(0);

	let layout = $derived(wallLayout(width, height));
	// Primitives, so resizing within the same layout doesn't rebuild the columns.
	let columnCount = $derived(layout.columns);
	let perColumn = $derived(layout.perColumn);
	let columns = $derived(width > 0 ? showcaseColumns(covers, columnCount, perColumn) : []);

	/** The window is larger than the wall, so the wall fades out at its edges. */
	let wide = $derived(windowWidth > wallMax.width);
	let tall = $derived(windowHeight > wallMax.height);

	// The wall is decoration: when the Catalogue is down there is simply none.
	onMount(() => {
		getShowcase().then(
			(c) => (covers = c),
			() => {}
		);
	});

	function shown(event: Event) {
		(event.currentTarget as HTMLImageElement).classList.add('shown');
	}
</script>

<svelte:window bind:innerWidth={windowWidth} bind:innerHeight={windowHeight} />

<div
	class="wall"
	class:wide
	class:tall
	class:ready={columns.length > 0}
	style:max-width="{wallMax.width}px"
	style:max-height="{wallMax.height}px"
	style:--column-width="{layout.columnWidth}px"
	style:--gap="{layout.gap}px"
	bind:clientWidth={width}
	bind:clientHeight={height}
	aria-hidden="true"
>
	<div class="columns">
		{#each columns as column, i (i)}
			<!-- Each column holds its covers twice and slides by one pass, so the loop is seamless. -->
			<div class="column" class:down={i % 2 === 1} style:--duration="{slideSeconds(layout, i)}s">
				{#each [...column, ...column] as cover, j (j)}
					<img src={cover} alt="" loading="lazy" decoding="async" onload={shown} />
				{/each}
			</div>
		{/each}
	</div>
</div>

<style>
	.wall {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		z-index: -1;
		margin: 0 auto;
		/* The large viewport height, so phones' collapsing address bars don't resize the wall. */
		height: 100vh;
		height: 100lvh;
		overflow: hidden;
		pointer-events: none;
		opacity: 0;
		transition: opacity 1.5s var(--ease);
	}
	.wall.ready {
		opacity: 1;
	}
	/* Fades the wall out towards the middle, where the heading and search are,
	   and towards its bottom, which is the window's or the wall's maximum. */
	.wall::after {
		content: '';
		position: absolute;
		inset: 0;
		background:
			radial-gradient(ellipse 55% 45% at 50% 35%, var(--bg) 20%, transparent 100%),
			linear-gradient(to bottom, transparent 55%, var(--bg) 100%);
	}
	/* In windows wider than the wall, its sides fade out too. */
	.wall.wide {
		mask-image: linear-gradient(to right, transparent, #000 15%, #000 85%, transparent);
	}
	.wall.tall::after {
		background:
			radial-gradient(ellipse 55% 45% at 50% 35%, var(--bg) 20%, transparent 100%),
			linear-gradient(to bottom, transparent 45%, var(--bg) 100%);
	}
	.columns {
		display: flex;
		justify-content: center;
		gap: var(--gap);
		opacity: var(--wall-opacity, 0.24);
		filter: saturate(0.85);
	}
	.column {
		flex: none;
		display: flex;
		flex-direction: column;
		gap: var(--gap);
		width: var(--column-width);
		animation: slide var(--duration) linear infinite;
		will-change: transform;
	}
	.column.down {
		animation-direction: reverse;
	}
	/* One pass of covers plus one gap, so the second pass lands exactly where the first began. */
	@keyframes slide {
		to {
			transform: translateY(calc(-50% - var(--gap) / 2));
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
	@media (max-width: 40rem) {
		img {
			border-radius: var(--radius-sm);
		}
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
