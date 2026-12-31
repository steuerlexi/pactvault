<script>
	import { onMount } from 'svelte'
	import { api } from '../api.js'
	import { navigate } from '../router.js'

	let { id } = $props() // null = neu, otherwise = edit

	let form = $state({
		name: '',
		category: '',
		provider: '',
		cost: 0,
		cycle: 'monatlich',
		next_payment: '',
		logo: '',
		url: '',
		details: '',
		status: 'active',
	})

	let categories = $state([])
	let loading = $state(false)
	let error = $state('')
	let submitting = $state(false)

	onMount(async () => {
		loading = true
		try {
			categories = (await api.listCategories()) || []
			if (id) {
				const c = await api.getContract(id)
				form = {
					name: c.name || '',
					category: c.category || '',
					provider: c.provider || '',
					cost: c.cost || 0,
					cycle: c.cycle || 'monatlich',
					next_payment: c.next_payment ? c.next_payment.split('T')[0] : '',
					logo: c.logo || '',
					url: c.url || '',
					details: c.details || '',
					status: c.status || 'active',
				}
			}
		} catch (err) {
			error = err.message
		} finally {
			loading = false
		}
	})

	async function submit(e) {
		e.preventDefault()
		error = ''
		submitting = true
		try {
			const payload = {
				...form,
				cost: parseFloat(form.cost) || 0,
				next_payment: form.next_payment || null,
			}
			if (id) {
				await api.updateContract(id, payload)
				navigate('/contract/' + id)
			} else {
				const created = await api.createContract(payload)
				navigate('/contract/' + created.id)
			}
		} catch (err) {
			error = err.message
		} finally {
			submitting = false
		}
	}

	function cancel() {
		if (id) {
			navigate('/contract/' + id)
		} else {
			navigate('/')
		}
	}
</script>

<section class="form-view">
	<button class="back" onclick={cancel}>← Abbrechen</button>
	<h2>{id ? 'Vertrag bearbeiten' : 'Neuer Vertrag'}</h2>

	{#if loading}
		<p class="muted center">Lädt …</p>
	{:else}
		<form onsubmit={submit} class="form">
			<label>
				Name *
				<input type="text" bind:value={form.name} required placeholder="z.B. Netflix" />
			</label>

			<label>
				Kategorie *
				<select bind:value={form.category} required>
					<option value="">— wählen —</option>
					{#each categories as c (c.name)}
						<option value={c.name}>{c.name}</option>
					{/each}
				</select>
			</label>

			<label>
				Anbieter
				<input type="text" bind:value={form.provider} placeholder="z.B. Netflix Inc" />
			</label>

			<div class="row">
				<label>
					Kosten (€) *
					<input
						type="number"
						bind:value={form.cost}
						required
						min="0"
						step="0.01"
						placeholder="0.00"
					/>
				</label>

				<label>
					Zyklus *
					<select bind:value={form.cycle} required>
						<option value="monatlich">monatlich</option>
						<option value="vierteljaehrlich">vierteljährlich</option>
						<option value="halbjahrlich">halbjährlich</option>
						<option value="jaehrlich">jährlich</option>
					</select>
				</label>
			</div>

			<div class="row">
				<label>
					Nächste Fälligkeit
					<input type="date" bind:value={form.next_payment} />
				</label>

				<label>
					Status *
					<select bind:value={form.status} required>
						<option value="active">aktiv</option>
						<option value="cancelled">gekündigt</option>
						<option value="pending">ausstehend</option>
					</select>
				</label>
			</div>

			<label>
				Logo-URL
				<input type="url" bind:value={form.logo} placeholder="https://…" />
			</label>

			<label>
				Website-URL
				<input type="url" bind:value={form.url} placeholder="https://…" />
			</label>

			<label>
				Details (Markdown)
				<textarea bind:value={form.details} rows="6" placeholder="Notizen, Kündigungsfrist, …"></textarea>
			</label>

			{#if error}
				<p class="error">{error}</p>
			{/if}

			<div class="actions">
				<button type="submit" disabled={submitting}>
					{submitting ? 'Speichert …' : id ? 'Aktualisieren' : 'Anlegen'}
				</button>
				<button type="button" onclick={cancel} disabled={submitting}>Abbrechen</button>
			</div>
		</form>
	{/if}
</section>

<style>
	.form-view {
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
	h2 {
		margin: 0 0 1rem;
	}
	.form {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		max-width: 40rem;
	}
	.row {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 1rem;
	}
	label {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		font-size: 0.9rem;
		color: var(--muted);
	}
	input,
	select,
	textarea {
		padding: 0.5rem 0.65rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		font-size: 0.95rem;
		font-family: inherit;
	}
	textarea {
		resize: vertical;
	}
	.actions {
		display: flex;
		gap: 0.5rem;
		margin-top: 0.5rem;
	}
	.actions button {
		padding: 0.6rem 1.2rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		cursor: pointer;
		font-size: 0.95rem;
	}
	.actions button[type='submit'] {
		background: var(--accent);
		color: #fff;
		border-color: var(--accent);
	}
	.actions button:disabled {
		opacity: 0.6;
		cursor: default;
	}
	.error {
		color: var(--danger);
		font-size: 0.9rem;
		margin: 0;
	}
	.muted {
		color: var(--muted);
	}
	.center {
		text-align: center;
		padding: 2rem 0;
	}
</style>