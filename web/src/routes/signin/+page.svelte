<script lang="ts">
	import Logo from '#lib/Logo.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { ApiError } from '#lib/api.ts';
	import { errorMessage } from '#lib/de.ts';
	import { afterSignIn, signIn } from '#lib/session.ts';

	let login = $state('');
	let password = $state('');
	let error = $state('');
	let busy = $state(false);

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			await signIn(login, password);
			// afterSignIn only allows paths inside weebs.
			// eslint-disable-next-line svelte/no-navigation-without-resolve
			await goto(afterSignIn(page.url.searchParams.get('next')), { invalidateAll: true });
		} catch (err) {
			error =
				err instanceof ApiError && err.status === 401
					? 'Benutzername, E-Mail oder Passwort ist falsch.'
					: errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Anmelden · weebs</title>
</svelte:head>

<section>
	<div class="card">
		<div class="logo"><Logo size="1.4rem" /></div>
		<h1>Willkommen zurück</h1>
		<p class="lead">Melde dich bei weebs an.</p>
		<form onsubmit={submit}>
			<label>
				<span>Benutzername oder E-Mail</span>
				<input bind:value={login} name="login" autocomplete="username" required />
			</label>
			<label>
				<span>Passwort</span>
				<input
					bind:value={password}
					name="password"
					type="password"
					autocomplete="current-password"
					required
				/>
			</label>
			{#if error}
				<p class="error" role="alert">{error}</p>
			{/if}
			<button class="btn" disabled={busy}>{busy ? 'Anmelden …' : 'Anmelden'}</button>
		</form>
	</div>
</section>

<style>
	section {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		place-items: center;
		min-height: 70dvh;
	}
	section::before {
		content: '';
		position: absolute;
		width: min(36rem, 100%);
		aspect-ratio: 1;
		z-index: -1;
		background:
			radial-gradient(closest-side at 35% 40%, rgb(109 74 255 / 0.3), transparent),
			radial-gradient(closest-side at 65% 60%, rgb(255 79 154 / 0.22), transparent);
		filter: blur(40px);
	}
	.card {
		width: 100%;
		max-width: 24rem;
		padding: 2.25rem 2rem 2rem;
		border-radius: var(--radius-lg);
		background: var(--surface);
		border: 1px solid var(--line);
		box-shadow: var(--shadow-lg);
		text-align: center;
	}
	.logo {
		margin: 0 0 1.5rem;
	}
	h1 {
		margin: 0;
		font-size: 1.6rem;
		font-weight: 800;
	}
	.lead {
		margin: 0.35rem 0 1.75rem;
		color: var(--muted);
	}
	form {
		display: grid;
		gap: 1rem;
		text-align: left;
	}
	label {
		display: grid;
		gap: 0.35rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	input {
		padding: 0.7rem 0.85rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface-2);
		font-size: 1rem;
		font-weight: 400;
		outline: none;
		transition:
			border-color 0.15s,
			box-shadow 0.15s,
			background 0.15s;
	}
	input:focus {
		border-color: var(--accent);
		background: var(--surface);
		box-shadow: 0 0 0 4px var(--accent-soft);
	}
	.error {
		margin: 0;
		padding: 0.6rem 0.8rem;
		border-radius: var(--radius-sm);
		background: var(--danger-soft);
		color: var(--danger);
		font-size: 0.9rem;
	}
	.btn {
		margin-top: 0.5rem;
		padding: 0.8rem;
	}
	@media (max-width: 24rem) {
		.card {
			padding: 1.75rem 1.25rem 1.5rem;
		}
	}
</style>
