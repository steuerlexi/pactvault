<script>
	import { api } from '../api.js'
	import { navigate } from '../router.js'

	let contracts = $state([])
	let loading = $state(true)
	let error = $state('')

	$effect(() => {
		load()
	})

	async function load() {
		loading = true
		error = ''
		try {
			contracts = (await api.listContracts()) || []
		} catch (err) {
			error = err.message
		} finally {
			loading = false
		}
	}

	function fmt(cost) {
		return new Intl.NumberFormat('de-DE', { style: 'currency', currency: 'EUR' }).format(cost)
	}
</script>

<section class="home">
	<header class="head">
		<h2>Verträge</h2>
		<button onclick={load} title="Neu laden">⟳</button>
	</header>

	{#if loading}
		<p class="muted">Lädt …</p>
	{:else if error}
		<p class="error">{error}</p>
	{:else if contracts.length === 0}
		<p class="muted">Noch keine Verträge. Das Anlegen/Bearbeiten folgt in C-04.</p>
	{:else}
		<ul class="list">
			{#each contracts as c (c.id)}
				<li>
					<button class="row" onclick={() => navigate('/contract/' + c.id)}>
						<span class="name">{c.name}</span>
						<span class="cat">{c.category}</span>
						<span class="cost">{fmt(c.cost)}</span>
						<span class="status {c.status}">{c.status}</span>
					</button>
				</li>
			{/each}
		</ul>
		<p class="muted hint">
			{contracts.length} Vertrag/Verträge — Grid, Filter &amp; Suche folgen in C-02.
		</p>
	{/if}
</section>

<style>
	.home {
		padding: 1rem;
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.head button {
		border: none;
		background: transparent;
		font-size: 1.2rem;
		cursor: pointer;
		color: var(--muted);
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.row {
		width: 100%;
		display: grid;
		grid-template-columns: 1fr auto auto auto;
		gap: 0.75rem;
		align-items: center;
		padding: 0.75rem 1rem;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: var(--card);
		cursor: pointer;
		text-align: left;
		font-size: 1rem;
		color: var(--text);
	}
	.name {
		font-weight: 600;
	}
	.cat {
		color: var(--muted);
		font-size: 0.85rem;
	}
	.cost {
		font-variant-numeric: tabular-nums;
	}
	.status {
		font-size: 0.75rem;
		padding: 0.15rem 0.5rem;
		border-radius: 999px;
		text-transform: uppercase;
	}
	.status.active {
		background: rgba(76, 175, 80, 0.15);
		color: #4caf50;
	}
	.status.cancelled {
		background: rgba(244, 67, 54, 0.15);
		color: #f44336;
	}
	.status.pending {
		background: rgba(255, 152, 0, 0.15);
		color: #ff9800;
	}
	.muted {
		color: var(--muted);
	}
	.error {
		color: var(--danger);
	}
	.hint {
		margin-top: 1rem;
		font-size: 0.85rem;
	}
</style>