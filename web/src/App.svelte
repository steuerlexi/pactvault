<script>
	import { onMount } from 'svelte'
	import { route, navigate } from './lib/router.js'
	import { api } from './lib/api.js'
	import Login from './lib/views/Login.svelte'
	import Home from './lib/views/Home.svelte'
	import Detail from './lib/views/Detail.svelte'
	import ContractForm from './lib/views/ContractForm.svelte'

	// auth: null = prüfe, false = Login zeigen, true = App zeigen
	let authed = $state(null)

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
	<div class="center muted">PactPilot wird geladen …</div>
{:else if !authed}
	<Login onsuccess={() => (authed = true)} />
{:else}
	<div class="app">
		<header class="topbar">
			<button class="brand" onclick={() => navigate('/')}>PactPilot</button>
			<button class="new-btn" onclick={() => navigate('/contract/new')} title="Neuen Vertrag anlegen">
				+ Neu
			</button>
			<nav>
				<button class={$route.path === '/' ? 'active' : ''} onclick={() => navigate('/')}>Verträge</button>
				<button class={$route.path === '/stats' ? 'active' : ''} onclick={() => navigate('/stats')}>Statistik</button>
				<button class={$route.path === '/settings' ? 'active' : ''} onclick={() => navigate('/settings')}>Einstellungen</button>
			</nav>
			<button class="logout" onclick={logout} title="Abmelden">Abmelden</button>
		</header>

		<main>
			{#if $route.path === '/'}
				<Home />
			{:else if isNew}
				<ContractForm />
			{:else if contractId}
				<Detail id={contractId} />
			{:else if editId}
				<ContractForm id={editId} />
			{:else if $route.path === '/stats'}
				<div class="placeholder">
					<h2>Statistik</h2>
					<p class="muted">Statistiken folgen in D-01.</p>
				</div>
			{:else if $route.path === '/settings'}
				<div class="placeholder">
					<h2>Einstellungen</h2>
					<p class="muted">Einstellungen (i18n, Dark Mode, Kategorien) folgen in C-05 / B-03.</p>
				</div>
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
		padding: 0.6rem 1rem;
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
</style>