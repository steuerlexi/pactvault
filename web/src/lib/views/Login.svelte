<script>
	import { onMount } from 'svelte'
	import { api, setToken, apiBase, getServerUrl, setServerUrl } from '../api.js'
	import { APP_VERSION } from '../version.js'

	let { onsuccess } = $props()

	let password = $state('')
	let error = $state('')
	let busy = $state(false)
	let oidcEnabled = $state(false)

	// Erweiterte Optionen: Server-URL für die Android-App (WebView). Ohne
	// gesetzte URL greift der Relativ-Modus "/api" — der funktioniert nur, wenn
	// SPA und API auf demselben Origin laufen (Web). In der APK muss die
	// Server-URL gesetzt werden, sonst "Failed to fetch".
	let showAdvanced = $state(false)
	let serverUrl = $state(getServerUrl())

	function saveServerUrl() {
		setServerUrl(serverUrl)
		showAdvanced = false
	}

	onMount(async () => {
		// Prüfen, ob OIDC konfiguriert ist (Story G-02).
		try {
			const cfg = await api.oidcConfig()
			oidcEnabled = !!(cfg && cfg.enabled)
		} catch {
			oidcEnabled = false
		}
	})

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

		{#if oidcEnabled}
			<div class="divider">oder</div>
			<a class="oidc-btn" href="{apiBase()}/auth/oidc/login">
				Mit OIDC anmelden
			</a>
		{/if}

		{#if error}
			<p class="error">{error}</p>
		{/if}

		<button
			type="button"
			class="advanced-toggle"
			onclick={() => (showAdvanced = !showAdvanced)}
		>
			{showAdvanced ? '▾ Erweiterte Optionen' : '▸ Erweiterte Optionen'}
		</button>
		{#if showAdvanced}
			<div class="advanced">
				<label for="server-url">Server-URL <span class="muted">(nur Android-App)</span></label>
				<input
					id="server-url"
					type="text"
					bind:value={serverUrl}
					placeholder="http://192.168.1.10:8080"
					autocomplete="off"
				/>
				<p class="hint">
					Adresse des PactVault-Servers. In der Web-Version leer lassen.
				</p>
				<button type="button" class="apply-btn" onclick={saveServerUrl}>Übernehmen</button>
			</div>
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
	.divider {
		margin: 0.75rem 0 0.25rem;
		text-align: center;
		font-size: 0.8rem;
		color: var(--muted);
		position: relative;
	}
	.oidc-btn {
		display: block;
		margin-top: 0.5rem;
		padding: 0.6rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 1rem;
		text-align: center;
		text-decoration: none;
		cursor: pointer;
	}
	.oidc-btn:hover {
		background: var(--hover, rgba(0, 0, 0, 0.04));
	}
	.advanced-toggle {
		margin-top: 1rem;
		padding: 0.25rem 0;
		border: none;
		background: transparent;
		color: var(--muted);
		font-size: 0.8rem;
		cursor: pointer;
		text-align: left;
	}
	.advanced {
		margin-top: 0.5rem;
		padding: 0.75rem;
		border-radius: 8px;
		border: 1px dashed var(--border);
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}
	.advanced label {
		font-size: 0.85rem;
	}
	.advanced input {
		padding: 0.5rem 0.6rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--bg);
		color: var(--text);
		font-size: 0.95rem;
	}
	.hint {
		margin: 0;
		font-size: 0.75rem;
		color: var(--muted);
	}
	.apply-btn {
		margin-top: 0.25rem;
		padding: 0.4rem;
		border-radius: 8px;
		border: 1px solid var(--accent);
		background: transparent;
		color: var(--accent);
		font-size: 0.9rem;
		cursor: pointer;
	}
</style>