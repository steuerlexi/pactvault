<script>
	import { marked } from 'marked'
	import { api } from '../api.js'
	import { navigate } from '../router.js'
	import {
		formatCost,
		cycleLabel,
		formatDate,
		statusLabel,
		monthlyCost,
		initial,
		formatAttrValue,
	} from '../format.js'
	import Icon from '../components/Icon.svelte'
	import { isIconName } from '../icons.js'

	let { id } = $props()

	let contract = $state(null)
	let loading = $state(true)
	let error = $state('')
	let duplicates = $state([])

	const html = $derived(contract ? marked.parse(contract.details || '') : '')

	// Daten laden — als $effect (statt onMount), damit der Inhalt auch neu
	// geladen wird, wenn sich die ID ohne Component-Remount ändert (Svelte 5
	// reused die Instanz bei Wechsel innerhalb desselben Router-Zweigs, z. B.
	// Duplikat-Link von Vertrag A zu Vertrag B).
	$effect(() => {
		const currentId = id
		let cancelled = false
		async function load() {
			loading = true
			error = ''
			contract = null
			duplicates = []
			try {
				const c = await api.getContract(currentId)
				if (cancelled) return
				contract = c
				// Duplikat-Hinweis (Story I-02): andere aktive Verträge mit gleichen
				// Attributen (z. B. doppelten Versicherungsschutz).
				if (c) {
					const dup = await api.contractDuplicates(currentId)
					if (cancelled) return
					duplicates = (dup && dup.matches) || []
				}
			} catch (err) {
				if (!cancelled) error = err.message
			} finally {
				if (!cancelled) loading = false
			}
		}
		load()
		return () => {
			cancelled = true
		}
	})

	async function del() {
		if (!confirm(`"${contract.name}" wirklich löschen?`)) return
		try {
			await api.deleteContract(id)
			navigate('/')
		} catch (err) {
			error = err.message
		}
	}

	function edit() {
		navigate(`/contract/${id}/edit`)
	}
</script>

<section class="detail">
	{#if loading}
		<p class="muted center">Lädt …</p>
	{:else if error}
		<p class="error center">{error}</p>
	{:else if !contract}
		<p class="muted center">Vertrag nicht gefunden.</p>
	{:else}
		<button class="back" onclick={() => navigate('/')}>← Zurück</button>

		<div class="hero">
			<span class="avatar big">
				{#if contract.logo}
					{#if isIconName(contract.logo)}
						<Icon name={contract.logo} size={44} />
					{:else}
						<img src={contract.logo} alt="" onerror={(e) => (e.currentTarget.style.display = 'none')} />
					{/if}
				{:else}
					<span class="initial">{initial(contract.name)}</span>
				{/if}
			</span>
			<div class="hero-text">
				<h2>{contract.name}</h2>
				{#if contract.provider}
					<p class="provider muted">{contract.provider}</p>
				{/if}
				<span class="status {contract.status}">{statusLabel(contract.status)}</span>
			</div>
		</div>

		<dl class="meta">
			<div><dt>Kategorie</dt><dd>{contract.category}</dd></div>
			<div><dt>Kosten</dt><dd>{formatCost(contract.cost)} / {cycleLabel(contract.cycle)}</dd></div>
			<div><dt>pro Monat</dt><dd>{formatCost(monthlyCost(contract.cost, contract.cycle))}</dd></div>
			<div><dt>Nächste Fälligkeit</dt><dd>{formatDate(contract.next_payment)}</dd></div>
		</dl>

		{#if contract.attributes && contract.attributes.length > 0}
			<div class="attrs">
				<h3>Attribute</h3>
				<dl class="attr-list">
					{#each contract.attributes as a}
						<div class="attr-item">
							<dt>{a.key}</dt>
							<dd>{formatAttrValue(a)}</dd>
						</div>
					{/each}
				</dl>
			</div>
		{/if}

		{#if duplicates.length > 0}
			<div class="duplicates">
				<h3>⚠ Möglicher doppelter Schutz</h3>
				<p class="muted small">
					Aktive Verträge mit mindestens einem gleichen Attribut:
				</p>
				{#each duplicates as m}
					<div class="dup-match">
						<span class="dup-attr">
							<strong>{m.attribute.key}:</strong> {formatAttrValue(m.attribute)}
						</span>
						<span class="dup-contracts">
							{#each m.contracts as c, ci}
								{#if ci > 0}, {/if}
								<a href="#/contract/{c.id}">{c.name}</a>
							{/each}
						</span>
					</div>
				{/each}
			</div>
		{/if}

		{#if contract.details}
			<article class="markdown">{@html html}</article>
		{:else}
			<p class="muted">Keine Details hinterlegt.</p>
		{/if}

		<div class="actions">
			<button onclick={edit}>Bearbeiten</button>
			<button class="danger" onclick={del}>Löschen</button>
			{#if contract.url}
				<a class="url" href={contract.url} target="_blank" rel="noreferrer">Zum Anbieter ↗</a>
			{/if}
		</div>
	{/if}
</section>

<style>
	.detail {
		padding: 1rem;
	}
	.back {
		border: none;
		background: transparent;
		color: var(--accent);
		cursor: pointer;
		font-size: 0.95rem;
		padding: 0;
		margin-bottom: 1rem;
	}
	.hero {
		display: flex;
		gap: 1rem;
		align-items: center;
		margin-bottom: 1.25rem;
	}
	.avatar.big {
		width: 4rem;
		height: 4rem;
		border-radius: 14px;
		background: var(--bg);
		display: grid;
		place-items: center;
		overflow: hidden;
	}
	.avatar.big img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.initial {
		font-size: 1.8rem;
		font-weight: 700;
		color: var(--muted);
	}
	.hero-text h2 {
		margin: 0 0 0.25rem;
	}
	.provider {
		margin: 0 0 0.4rem;
	}
	.status {
		font-size: 0.75rem;
		padding: 0.15rem 0.6rem;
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
	.meta {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
		gap: 0.75rem;
		margin: 0 0 1.25rem;
		padding: 1rem;
		border-radius: 12px;
		background: var(--card);
		border: 1px solid var(--border);
	}
	.meta dt {
		font-size: 0.75rem;
		color: var(--muted);
		text-transform: uppercase;
		letter-spacing: 0.03em;
	}
	.meta dd {
		margin: 0.15rem 0 0;
		font-weight: 600;
	}
	.attrs {
		margin-bottom: 1.25rem;
	}
	.attrs h3 {
		margin: 0 0 0.5rem;
		font-size: 1rem;
	}
	.attr-list {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
		gap: 0.5rem;
		margin: 0;
		padding: 1rem;
		border-radius: 12px;
		background: var(--card);
		border: 1px solid var(--border);
	}
	.attr-item dt {
		font-size: 0.75rem;
		color: var(--muted);
		text-transform: uppercase;
		letter-spacing: 0.03em;
	}
	.attr-item dd {
		margin: 0.15rem 0 0;
		font-weight: 600;
		word-break: break-word;
	}
	.duplicates {
		margin-bottom: 1.25rem;
		padding: 1rem;
		border-radius: 12px;
		background: rgba(255, 152, 0, 0.08);
		border: 1px solid rgba(255, 152, 0, 0.4);
	}
	.duplicates h3 {
		margin: 0 0 0.25rem;
		font-size: 1rem;
		color: #ff9800;
	}
	.dup-match {
		display: flex;
		flex-wrap: wrap;
		gap: 0.25rem 0.75rem;
		align-items: baseline;
		padding: 0.4rem 0;
		border-top: 1px solid rgba(255, 152, 0, 0.2);
	}
	.dup-match:first-of-type {
		border-top: none;
	}
	.dup-attr {
		font-size: 0.9rem;
	}
	.dup-contracts a {
		color: var(--accent);
		text-decoration: none;
		font-weight: 600;
	}
	.dup-contracts a:hover {
		text-decoration: underline;
	}
	.small {
		font-size: 0.8rem;
		margin: 0 0 0.25rem;
	}
	.markdown {
		padding: 1rem;
		border-radius: 12px;
		background: var(--card);
		border: 1px solid var(--border);
		margin-bottom: 1.25rem;
		line-height: 1.6;
	}
	.markdown :global(h1),
	.markdown :global(h2),
	.markdown :global(h3) {
		margin: 0.75rem 0 0.5rem;
	}
	.markdown :global(p) {
		margin: 0.5rem 0;
	}
	.markdown :global(code) {
		background: var(--bg);
		padding: 0.1rem 0.35rem;
		border-radius: 4px;
		font-size: 0.9em;
	}
	.markdown :global(pre) {
		background: var(--bg);
		padding: 0.75rem;
		border-radius: 8px;
		overflow-x: auto;
	}
	.markdown :global(ul),
	.markdown :global(ol) {
		padding-left: 1.25rem;
	}
	.actions {
		display: flex;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	.actions button,
	.actions .url {
		padding: 0.5rem 1rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		cursor: pointer;
		font-size: 0.95rem;
		text-decoration: none;
	}
	.actions button.danger {
		color: var(--danger);
		border-color: var(--danger);
	}
	.muted {
		color: var(--muted);
	}
	.error {
		color: var(--danger);
	}
	.center {
		text-align: center;
		padding: 2rem 0;
	}
</style>