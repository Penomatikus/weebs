<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Logo from '#lib/Logo.svelte';
	import { errorMessage } from '#lib/de.ts';
	import { acceptInvite, signUp } from '#lib/groups.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let invite = $derived(data.invite);

	let username = $state('');
	let email = $state('');
	let password = $state('');
	let again = $state('');
	let error = $state('');
	let busy = $state(false);

	/** What a Username may look like, for the browser's own check. */
	const usernamePattern = '[A-Za-z0-9_\\-]{3,20}';

	async function join() {
		busy = true;
		error = '';
		try {
			const groupId = await acceptInvite(data.token);
			await goto(resolve('/groups/[id]', { id: String(groupId) }), { invalidateAll: true });
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}

	async function register(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		if (password !== again) {
			error = 'Die Passwörter stimmen nicht überein.';
			return;
		}
		busy = true;
		try {
			await signUp(data.token, username, email, password);
			if (invite?.groupId) {
				await goto(resolve('/groups/[id]', { id: String(invite.groupId) }), {
					invalidateAll: true
				});
			} else {
				await goto(resolve('/'), { invalidateAll: true });
			}
		} catch (err) {
			error = errorMessage(err);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Einladung · weebs</title>
</svelte:head>

<section>
	<div class="card">
		<div class="logo"><Logo size="1.4rem" /></div>
		{#if !invite}
			<h1>Einladung ungültig</h1>
			<p class="lead">
				Dieser Einladungslink ist ungültig, schon benutzt oder abgelaufen. Bitte um einen neuen.
			</p>
		{:else if data.user}
			{#if invite.groupId}
				<h1>{invite.groupName}</h1>
				<p class="lead"><strong>{invite.invitedBy}</strong> lädt dich in die Gruppe ein.</p>
				<button class="btn wide" disabled={busy} onclick={join}>Beitreten</button>
			{:else}
				<h1>Du hast schon ein Konto</h1>
				<p class="lead">Dieser Link ist für jemanden, der sich neu registriert. Gib ihn weiter.</p>
			{/if}
		{:else}
			<h1>{invite.groupName ? invite.groupName : 'Willkommen bei weebs'}</h1>
			<p class="lead">
				<strong>{invite.invitedBy}</strong> lädt dich {invite.groupName
					? 'in die Gruppe'
					: 'zu weebs'} ein.
			</p>
			<form onsubmit={register}>
				<label>
					<span>Benutzername</span>
					<input
						bind:value={username}
						autocomplete="username"
						pattern={usernamePattern}
						title="3 bis 20 Zeichen: Buchstaben, Ziffern, _ und -"
						required
					/>
				</label>
				<label>
					<span>E-Mail</span>
					<input bind:value={email} type="email" autocomplete="email" required />
				</label>
				<label>
					<span>Passwort <small>(mindestens 10 Zeichen)</small></span>
					<input
						bind:value={password}
						type="password"
						autocomplete="new-password"
						minlength="10"
						required
					/>
				</label>
				<label>
					<span>Passwort wiederholen</span>
					<input
						bind:value={again}
						type="password"
						autocomplete="new-password"
						minlength="10"
						required
					/>
				</label>
				<button class="btn" disabled={busy}>
					{busy ? 'Konto wird angelegt …' : 'Konto anlegen'}
				</button>
			</form>
			<p class="other">
				Schon ein Konto?
				<a href="{resolve('/signin')}?next={encodeURIComponent(`/invite/${data.token}`)}">
					Anmelden
				</a>
			</p>
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</div>
</section>

<style>
	section {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		place-items: center;
		min-height: 70dvh;
	}
	.card {
		width: 100%;
		max-width: 26rem;
		padding: 2.25rem 2rem 2rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		background: var(--surface);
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
		margin: 0.4rem 0 1.5rem;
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
	small {
		color: var(--muted);
		font-weight: 400;
	}
	input {
		padding: 0.7rem 0.85rem;
		border: 1px solid var(--line);
		border-radius: var(--radius-sm);
		background: var(--surface-2);
		font-size: 1rem;
		font-weight: 400;
		outline: none;
	}
	input:focus {
		border-color: var(--accent);
		background: var(--surface);
		box-shadow: 0 0 0 4px var(--accent-soft);
	}
	.btn {
		margin-top: 0.5rem;
		padding: 0.8rem;
	}
	.wide {
		width: 100%;
	}
	.other {
		margin: 1.25rem 0 0;
		color: var(--muted);
		font-size: 0.9rem;
	}
	.error {
		margin: 1rem 0 0;
		padding: 0.6rem 0.8rem;
		border-radius: var(--radius-sm);
		background: var(--danger-soft);
		color: var(--danger);
		font-size: 0.9rem;
	}
	@media (max-width: 24rem) {
		.card {
			padding: 1.75rem 1.25rem 1.5rem;
		}
	}
</style>
