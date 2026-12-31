<script>
	import { onMount } from 'svelte'
	import { route, navigate } from './lib/router.js'
	import { api, setToken } from './lib/api.js'
	import { checkForUpdate, dismissUpdate, openExternal } from './lib/update.js'
	import { APP_VERSION } from './lib/version.js'
	import Login from './lib/views/Login.svelte'
	import Home from './lib/views/Home.svelte'
	import ContractForm from './lib/views/ContractForm.svelte'
	import Settings from './lib/views/Settings.svelte'
	import Stats from './lib/views/Stats.svelte'
	import Duplicates from './lib/views/Duplicates.svelte'

	// auth: null = prüfe, false = Login zeigen, true = App zeigen
	let authed = $state(null)

	// Update-Check (Story F-03): gedrosselter Auto-Check, sobald eingeloggt.
	// Als $effect (nicht in onMount), damit BEIDE Pfade abgedeckt sind:
	// bestehende Session beim Start UND frischer Login (onsuccess setzt
	// authed erst nach dem onMount-Lauf).
	let updateInfo = $state(null)

	$effect(() => {
		if (authed !== true) {
			updateInfo = null
			return
		}
		checkForUpdate().then((r) => {
			if (r && r.hasUpdate) updateInfo = r
		})
	})

	onMount(async () => {
		try {
			await api.listCategories() // leichter geschützter Endpoint als Auth-Probe
			authed = true
		} catch {
			authed = false
		}
	})

	async function logout() {
		try {
			await api.logout()
		} catch {
			/* ignorieren — trotzdem UI zurücksetzen */
		}
		setToken('')
		authed = false
		navigate('/')
	}

	const segs = $derived($route.path.split('/').filter(Boolean))
	const contractId = $derived(
		segs[0] === 'contract' && segs[1] && segs[1] !== 'new' && !segs[2] ? segs[1] : null
	)
	const isNew = $derived(segs[0] === 'contract' && segs[1] === 'new')
	const editId = $derived(
		segs[0] === 'contract' && segs[1] && segs[2] === 'edit' ? segs[1] : null
	)
</script>

{#if authed === null}
	<div class="center muted">PactVault wird geladen …</div>
{:else if !authed}
	<Login onsuccess={() => (authed = true)} />
{:else}
	<div class="app">
		<header class="topbar">
			<button class="brand" onclick={() => navigate('/')}>PactVault</button>
			<button class="new-btn" onclick={() => navigate('/contract/new')} title="Neuen Vertrag anlegen">
				+ Neu
			</button>
			<nav>
				<button class={$route.path === '/' ? 'active' : ''} onclick={() => navigate('/')}>Verträge</button>
				<button class={$route.path === '/stats' ? 'active' : ''} onclick={() => navigate('/stats')}>Statistik</button>
				<button class={$route.path === '/duplicates' ? 'active' : ''} onclick={() => navigate('/duplicates')}>Duplikate</button>
				<button class={$route.path === '/settings' ? 'active' : ''} onclick={() => navigate('/settings')}>Einstellungen</button>
			</nav>
			<button class="logout" onclick={logout} title="Abmelden">Abmelden</button>
		</header>

		{#if updateInfo && updateInfo.hasUpdate && !updateInfo.dismissed}
			<div class="update-banner" role="status">
				<span>
					🎉 PactVault v{updateInfo.latest} ist verfügbar
					<span class="update-current">(du hast v{APP_VERSION})</span>
				</span>
				{#if updateInfo.apkUrl}
					<button class="update-open" onclick={() => openExternal(updateInfo.apkUrl)}>
						📥 APK laden
					</button>
				{/if}
				<button class="update-open" onclick={() => openExternal(updateInfo.url)}>
					{updateInfo.apkUrl ? 'Release-Notes' : 'Herunterladen'}
				</button>
				<button
					class="update-later"
					onclick={() => {
						dismissUpdate(updateInfo.latest)
						updateInfo = null
					}}
				>
					Später
				</button>
			</div>
		{/if}

		<main>
			{#if $route.path === '/'}
				<Home />
			{:else if isNew}
				<ContractForm />
			{:else if contractId}
				<!-- J-01: Klick auf einen Vertrag öffnet ihn direkt editierbar. -->
				<ContractForm id={contractId} />
			{:else if editId}
				<!-- Alt-Link-Kompatibilität: /contract/{id}/edit → derselbe View. -->
				<ContractForm id={editId} />
			{:else if $route.path === '/stats'}
				<Stats />
			{:else if $route.path === '/duplicates'}
				<Duplicates />
			{:else if $route.path === '/settings'}
				<Settings />
			{:else}
				<div class="placeholder">
					<h2>Nicht gefunden</h2>
					<p class="muted">Seite {$route.path} existiert nicht.</p>
				</div>
			{/if}
		</main>
	</div>
{/if}

<style>
	.app {
		min-height: 100vh;
		display: flex;
		flex-direction: column;
	}
	.topbar {
		display: flex;
		align-items: center;
		gap: 1rem;
		/* Safe Area: ab Android 15 (targetSdk 35) ist Edge-to-Edge erzwungen —
		   der Header trägt die Statusleisten-Höhe als Padding mit sich. */
		padding: calc(0.6rem + env(safe-area-inset-top, 0px)) 1rem 0.6rem;
		border-bottom: 1px solid var(--border);
		background: var(--card);
		position: sticky;
		top: 0;
	}
	.brand {
		font-weight: 700;
		font-size: 1.1rem;
		border: none;
		background: transparent;
		color: var(--accent);
		cursor: pointer;
		padding: 0;
	}
	.new-btn {
		border: 1px solid var(--accent);
		background: transparent;
		color: var(--accent);
		padding: 0.35rem 0.75rem;
		border-radius: 8px;
		cursor: pointer;
		font-size: 0.85rem;
		font-weight: 600;
	}
	.new-btn:hover {
		background: var(--accent);
		color: #fff;
	}
	.topbar nav {
		display: flex;
		gap: 0.25rem;
		flex: 1;
	}
	.topbar nav button {
		border: none;
		background: transparent;
		color: var(--muted);
		padding: 0.4rem 0.75rem;
		border-radius: 8px;
		cursor: pointer;
		font-size: 0.95rem;
	}
	.topbar nav button.active {
		color: var(--text);
		background: var(--bg);
	}
	.logout {
		border: 1px solid var(--border);
		background: transparent;
		color: var(--muted);
		padding: 0.35rem 0.75rem;
		border-radius: 8px;
		cursor: pointer;
		font-size: 0.85rem;
	}
	main {
		flex: 1;
		max-width: 60rem;
		width: 100%;
		margin: 0 auto;
		/* Geste navigationsleiste unten nicht überdecken */
		padding-bottom: env(safe-area-inset-bottom, 0px);
	}
	.update-banner {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		flex-wrap: wrap;
		padding: 0.6rem 1rem;
		background: var(--accent);
		color: #fff;
		font-size: 0.9rem;
	}
	.update-current {
		opacity: 0.75;
	}
	.update-open {
		border: none;
		background: #fff;
		color: var(--accent);
		padding: 0.3rem 0.8rem;
		border-radius: 8px;
		cursor: pointer;
		font-size: 0.85rem;
		font-weight: 600;
	}
	.update-later {
		border: 1px solid rgba(255, 255, 255, 0.6);
		background: transparent;
		color: #fff;
		padding: 0.3rem 0.8rem;
		border-radius: 8px;
		cursor: pointer;
		font-size: 0.85rem;
	}
	.center {
		min-height: 100vh;
		display: grid;
		place-items: center;
	}
	.placeholder {
		padding: 2rem 1rem;
		text-align: center;
	}
	.muted {
		color: var(--muted);
	}

	/* Schmale Displays (Smartphone): Nav in zweite Zeile, horizontal scrollbar,
	   damit "Einstellungen" und "Abmelden" nicht abgeschnitten werden. */
	@media (max-width: 640px) {
		.topbar {
			flex-wrap: wrap;
			row-gap: 0.4rem;
			column-gap: 0.75rem;
		}
		.topbar nav {
			order: 3;
			flex: 1 1 100%;
			overflow-x: auto;
			-webkit-overflow-scrolling: touch;
			scrollbar-width: none;
		}
		.topbar nav::-webkit-scrollbar {
			display: none;
		}
		.topbar nav button {
			flex-shrink: 0;
		}
		.logout {
			margin-left: auto;
		}
	}
</style>