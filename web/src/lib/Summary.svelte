<script lang="ts">
	/** A plot summary, cut to three lines until the User asks for more. */
	let { text }: { text: string } = $props();

	let open = $state(false);
	let paragraph: HTMLParagraphElement | undefined = $state();
	let width = $state(0);
	/** Whether the closed summary hides text, so "Mehr anzeigen" is worth showing. */
	let cut = $state(false);

	$effect(() => {
		// Measure again when the width or the text changes.
		void width;
		void text;
		if (paragraph && !open) {
			cut = paragraph.scrollHeight > paragraph.clientHeight + 1;
		}
	});
</script>

<div class="summary">
	<p bind:this={paragraph} bind:clientWidth={width} class:open>{text}</p>
	{#if cut || open}
		<button type="button" aria-expanded={open} onclick={() => (open = !open)}>
			{open ? 'Weniger anzeigen' : 'Mehr anzeigen'}
		</button>
	{/if}
</div>

<style>
	.summary {
		display: grid;
		justify-items: start;
		gap: 0.15rem;
		max-width: 70ch;
	}
	p {
		margin: 0;
		font-size: 0.95rem;
		line-height: 1.55;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	p.open {
		display: block;
	}
	button {
		padding: 0.2rem 0;
		border: 0;
		background: none;
		color: var(--accent);
		font-size: 0.875rem;
		font-weight: 600;
		cursor: pointer;
	}
	@media (pointer: coarse) {
		button {
			min-height: 2.5rem;
		}
	}
</style>
