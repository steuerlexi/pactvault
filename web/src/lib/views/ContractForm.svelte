<script>
	import { onMount } from 'svelte'
	import { api } from '../api.js'
	import { navigate } from '../router.js'
	import Icon from '../components/Icon.svelte'
	import IconPicker from '../components/IconPicker.svelte'
	import { searchIcons, isIconName } from '../icons.js'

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
		attributes: [],
	})

	let categories = $state([])
	let loading = $state(false)
	let error = $state('')
	let submitting = $state(false)

	// Attribut-Editor (Story I-02): bekannte Schlüssel aus allen Verträgen
	// als Auto-Vorschlag (datalist).
	let knownAttrKeys = $state([])

	function addAttr() {
		form.attributes.push({ key: '', type: 'text', value: '' })
	}

	function removeAttr(i) {
		form.attributes.splice(i, 1)
	}

	// Iconify-Integration (Story H-01): Picker + Auto-Vorschläge vom Anbieter.
	let showLogoPicker = $state(false)
	let suggestions = $state([])
	let suggestTimer = null

	// Debounced Suche: wenn der Nutzer den Anbieter tippt, schlagen wir
	// passende Icons vor (nur wenn kein Icon-Name gesetzt ist).
	function onProviderInput() {
		clearTimeout(suggestTimer)
		const p = form.provider.trim()
		if (!p || isIconName(form.logo)) {
			suggestions = []
			return
		}
		suggestTimer = setTimeout(async () => {
			suggestions = await searchIcons(p, 6)
		}, 400)
	}

	function pickSuggestion(name) {
		form.logo = name
		suggestions = []
		showLogoPicker = false
	}

	onMount(async () => {
		loading = true
		try {
			categories = (await api.listCategories()) || []
			// Bekannte Attribut-Schlüssel für Auto-Vervollständigung sammeln.
			const all = (await api.listContracts()) || []
			const keys = new Set()
			for (const c of all) {
				for (const a of c.attributes || []) {
					if (a.key) keys.add(a.key)
				}
			}
			knownAttrKeys = [...keys].sort((a, b) => a.localeCompare(b))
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
					attributes: (c.attributes || []).map((a) => ({ ...a })),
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
				// Unvollständig angelegte, leere Zeilen verwerfen; halb ausgefüllte
				// Zeilen gehen raus und werden vom Backend validiert (hilfreiche Fehler).
				attributes: form.attributes.filter(
					(a) => a.key.trim() !== '' || a.value.trim() !== ''
				),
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
				<input
					type="text"
					bind:value={form.provider}
					oninput={onProviderInput}
					placeholder="z.B. Netflix Inc"
				/>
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

			<div class="logo-field">
				<label class="logo-url">
					Logo (URL oder Iconify-Name, z.B. mdi:netflix)
					<input type="text" bind:value={form.logo} placeholder="https://… oder mdi:netflix" />
				</label>
				{#if form.logo}
					<span class="logo-preview" title={form.logo}><Icon name={form.logo} size={36} /></span>
				{/if}
				<button
					type="button"
					class="picker-toggle"
					onclick={() => (showLogoPicker = !showLogoPicker)}
				>
					{showLogoPicker ? 'Picker aus' : 'Icon suchen …'}
				</button>
			</div>
			{#if showLogoPicker}
				<IconPicker
					value={form.logo}
					onselect={(name) => {
						form.logo = name
						if (name) showLogoPicker = false
					}}
				/>
			{/if}
			{#if suggestions.length > 0}
				<div class="suggest-row">
					<span class="muted small">Vorschläge für „{form.provider}“:</span>
					<div class="suggest-chips">
						{#each suggestions as name (name)}
							<button
								type="button"
								class="suggest-chip"
								onclick={() => pickSuggestion(name)}
								title={name}
							>
								<Icon name={name} size={18} />
								<code>{name}</code>
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<div class="attrs-field">
				<span class="attrs-title">Attribute</span>
				{#if form.attributes.length === 0}
					<p class="muted small attrs-hint">
						Freie Felder für Zusatzinfos — z. B. Versicherungsschutz, Garantie bis,
						Kündigungsdatum. So lässt sich z. B. doppelten Versicherungsschutz erkennen.
					</p>
				{/if}
				{#each form.attributes as a, i}
					<div class="attr-row">
						<select bind:value={a.type} title="Typ" onchange={() => (a.value = '')}>
							<option value="text">Text</option>
							<option value="number">Zahl</option>
							<option value="date">Datum</option>
						</select>
						<input
							type="text"
							bind:value={a.key}
							list="attr-key-suggestions"
							placeholder="Schlüssel"
							maxlength="40"
						/>
						{#if a.type === 'date'}
							<input type="date" bind:value={a.value} />
						{:else if a.type === 'number'}
							<input type="text" inputmode="decimal" bind:value={a.value} placeholder="Wert" />
						{:else}
							<input type="text" bind:value={a.value} placeholder="Wert" maxlength="200" />
						{/if}
						<button
							type="button"
							class="attr-remove"
							onclick={() => removeAttr(i)}
							title="Attribut entfernen"
						>
							×
						</button>
					</div>
				{/each}
				<datalist id="attr-key-suggestions">
					{#each knownAttrKeys as k (k)}
						<option value={k} />
					{/each}
				</datalist>
				<button type="button" class="attr-add" onclick={addAttr}>+ Attribut hinzufügen</button>
			</div>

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
	.logo-field {
		display: flex;
		align-items: flex-end;
		gap: 0.5rem;
	}
	.logo-url {
		flex: 1;
	}
	.logo-preview {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 2.75rem;
		height: 2.75rem;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: var(--bg);
		flex-shrink: 0;
	}
	.picker-toggle {
		padding: 0.5rem 0.75rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--accent);
		cursor: pointer;
		font-size: 0.9rem;
		flex-shrink: 0;
	}
	.suggest-row {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
	}
	.suggest-chips {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
	}
	.suggest-chip {
		display: inline-flex;
		align-items: center;
		gap: 0.35rem;
		padding: 0.3rem 0.6rem;
		border-radius: 999px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		cursor: pointer;
		font-size: 0.85rem;
	}
	.suggest-chip:hover {
		border-color: var(--accent);
	}
	.suggest-chip code {
		font-size: 0.8rem;
	}
	.small {
		font-size: 0.8rem;
	}
	.attrs-field {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.attrs-title {
		font-size: 0.9rem;
		color: var(--muted);
	}
	.attrs-hint {
		margin: 0;
	}
	.attr-row {
		display: grid;
		grid-template-columns: 6.5rem 1fr 1fr auto;
		gap: 0.5rem;
		align-items: center;
	}
	.attr-row select,
	.attr-row input {
		padding: 0.5rem 0.65rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
		color: var(--text);
		font-size: 0.95rem;
		font-family: inherit;
		width: 100%;
	}
	.attr-remove {
		border: none;
		background: transparent;
		color: var(--danger);
		font-size: 1.3rem;
		line-height: 1;
		cursor: pointer;
		padding: 0.25rem 0.5rem;
	}
	.attr-add {
		align-self: flex-start;
		padding: 0.4rem 0.8rem;
		border-radius: 8px;
		border: 1px dashed var(--border);
		background: transparent;
		color: var(--accent);
		cursor: pointer;
		font-size: 0.9rem;
	}
</style>