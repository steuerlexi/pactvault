<script>
	import { api, setToken } from '../api.js'
	import { APP_VERSION } from '../version.js'

	let { onsuccess } = $props()

	let password = $state('')
	let error = $state('')
	let busy = $state(false)

	async function submit(e) {
		e.preventDefault()
		error = ''
		busy = true
		try {
			const res = await api.login(password)
			// Android-App (WebView): Token für Authorization-Header merken.
			if (res && res.token) setToken(res.token)
			onsuccess?.()
		} catch (err) {
			error = err.message
		} finally {
			busy = false
		}
	}
</script>

<div class="login-wrap">
	<form class="login" onsubmit={submit}>
		<h1>PactVault</h1>
		<p class="sub">Verträge &amp; Abonnements verwalten</p>

		<label for="pw">Passwort</label>
		<input
			id="pw"
			type="password"
			bind:value={password}
			placeholder="••••••••"
			autocomplete="current-password"
			required
		/>

		<button type="submit" disabled={busy || !password}>
			{busy ? '…' : 'Anmelden'}
		</button>

		{#if error}
			<p class="error">{error}</p>
		{/if}

		<p class="version-foot">v{APP_VERSION}</p>
	</form>
</div>

<style>
	.login-wrap {
		min-height: 100vh;
		display: grid;
		place-items: center;
		padding: 1rem;
	}
	.login {
		width: 100%;
		max-width: 22rem;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
		padding: 2rem;
		border-radius: 12px;
		background: var(--card);
		box-shadow: 0 2px 12px rgba(0, 0, 0, 0.15);
	}
	h1 {
		margin: 0;
		font-size: 1.6rem;
	}
	.sub {
		margin: 0 0 1rem;
		color: var(--muted);
		font-size: 0.9rem;
	}
	label {
		font-size: 0.85rem;
		color: var(--muted);
	}
	input {
		padding: 0.6rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 1rem;
	}
	button {
		margin-top: 0.5rem;
		padding: 0.6rem;
		border-radius: 8px;
		border: none;
		background: var(--accent);
		color: #fff;
		font-size: 1rem;
		cursor: pointer;
	}
	button:disabled {
		opacity: 0.6;
		cursor: default;
	}
	.error {
		color: var(--danger);
		font-size: 0.85rem;
		margin: 0.25rem 0 0;
	}
	.version-foot {
		margin: 0.75rem 0 0;
		font-size: 0.75rem;
		text-align: center;
		color: var(--muted);
	}
</style>