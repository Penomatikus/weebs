<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
</script>

<svelte:head>
	<title>{page.status} · weebs</title>
</svelte:head>

<section>
	<p class="code">{page.status}</p>
	<h1>{page.status === 404 ? 'Nicht gefunden' : 'Etwas ist schiefgelaufen'}</h1>
	<p class="message">{page.error?.message}</p>
	<a class="btn" href={resolve('/')}>Zurück zur Suche</a>
</section>

<style>
	section {
		display: grid;
		justify-items: center;
		gap: 0.75rem;
		padding: 5rem 0;
		text-align: center;
	}
	.code {
		margin: 0;
		font-size: clamp(4rem, 14vw, 7rem);
		font-weight: 800;
		line-height: 1;
		letter-spacing: -0.05em;
		background: var(--gradient);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
	h1 {
		margin: 0;
		font-size: 1.6rem;
	}
	.message {
		margin: 0 0 1rem;
		color: var(--muted);
	}
</style>
