<script>
	// Vertrag-Formular — simultan die direkt bearbeitbare Vertrag-Ansicht (J-01).
	// `/contract/{id}` rendert diese Komponente (statt der früheren read-only
	// Detail-Ansicht): Ein Klick auf einen Vertrag öffnet ihn direkt editierbar.
	// Details werden mit dem MarkdownEditor (Live-Vorschau) erfasst.
	import { api } from '../api.js'
	import { navigate } from '../router.js'
	import { formatAttrValue, formatDate, cancellationDeadline, formatFileSize } from '../format.js'
	import Icon from '../components/Icon.svelte'
	import IconPicker from '../components/IconPicker.svelte'
	import MarkdownEditor from '../components/MarkdownEditor.svelte'
	import { searchIcons, isIconName } from '../icons.js'

	let { id } = $props() // null = neu, otherwise = edit

	let form = $state({
		name: '',
		category: '',
		provider: '',
		cost: 0,
		cycle: 'monatlich',
		next_payment: '',
		notice_months: '',
		logo: '',
		url: '',
		details: '',
		status: 'active',
		attributes: [],
	})

	// Live-Vorschau der Kündigungs-Deadline (REQ-106): gleiche Regel wie
	// Go's time.AddDate (pure Funktion in format.js, unit-testbar).
	let deadlinePreview = $derived(
		cancellationDeadline(form.next_payment, parseInt(form.notice_months, 10))
	)

	let categories = $state([])
	let loading = $state(true)
	let error = $state('')
	let submitting = $state(false)
	let justSaved = $state(false)

	// Attribut-Editor (Story I-02): bekannte Schlüssel aus allen Verträgen
	// als Auto-Vorschlag (datalist).
	let knownAttrKeys = $state([])

	// Duplikat-Hinweis (aus I-02, jetzt hier im Editier-View): andere aktive
	// Verträge mit mindestens gleichem Attribut.
	let duplicates = $state([])

	// ---- Dateianhänge (Phase N, REQ-119) ----
	let attachments = $state([]) // gespeicherte Anhänge des aktuellen Vertrags
	let selectedFiles = $state([]) // im Datei-Input gewählt, noch nicht hochgeladen
	let uploading = $state(false)
	// ID eines gerade angelegten Vertrags (Route ist noch /contract/new,
	// bis navigiert wird). Damit werden hochgeladen/aktualisiert, ohne dass
	// ein zweiter Speichern-Klick einen Duplikat-Vertrag anlegt.
	let createdId = $state(null)
	const effectiveId = $derived(id || createdId)

	function resetAttachmentState() {
		attachments = []
		selectedFiles = []
		uploading = false
	}

	async function refreshAttachments() {
		if (!effectiveId) {
			attachments = []
			return
		}
		try {
			const res = await api.listAttachments(effectiveId)
			attachments = (res && res.attachments) || []
		} catch {
			attachments = []
		}
	}

	function onFilePick(e) {
		selectedFiles = Array.from(e.target.files || [])
		e.target.value = '' // Input zurücksetzen (selbe Datei wählbar)
	}

	// Lädt die gewählten Dateien hoch; liefert true bei vollständigem Erfolg.
	async function uploadTo(contractId, files) {
		uploading = true
		error = ''
		const failed = []
		for (const f of files) {
			try {
				await api.uploadAttachment(contractId, f)
			} catch (err) {
				failed.push(`${f.name}: ${err.message}`)
			}
		}
		uploading = false
		if (failed.length > 0) {
			error = `Upload fehlgeschlagen — ${failed.join('; ')}`
			return false
		}
		await refreshAttachments()
		return true
	}

	async function uploadSelected() {
		if (selectedFiles.length === 0 || !effectiveId) return
		const files = selectedFiles
		const ok = await uploadTo(effectiveId, files)
		if (ok) selectedFiles = []
	}

	async function removeAttachment(a) {
		if (!confirm(`„${a.filename}“ wirklich löschen?`)) return
		try {
			await api.deleteAttachment(a.id)
			attachments = attachments.filter((x) => x.id !== a.id)
		} catch (err) {
			error = err.message
		}
	}

	async function download(a) {
		try {
			await api.downloadAttachment(a.id, a.filename)
		} catch (err) {
			error = err.message
		}
	}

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

	// Laden als $effect (statt onMount): Svelte 5 reused die Component-Instanz
	// bei ID-Wechsel ohne Remount (z. B. Duplikat-Link von Vertrag A zu B oder
	// Speichern → neuer Vertrag). Nur onMount ließe alte Daten hängen.
	$effect(() => {
		const currentId = id
		let cancelled = false
		async function load() {
			loading = true
			error = ''
			duplicates = []
			resetAttachmentState()
			createdId = null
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
				if (cancelled) return
				knownAttrKeys = [...keys].sort((a, b) => a.localeCompare(b))

				if (currentId) {
					const c = await api.getContract(currentId)
					if (cancelled) return
					form = {
						name: c.name || '',
						category: c.category || '',
						provider: c.provider || '',
						cost: c.cost || 0,
						cycle: c.cycle || 'monatlich',
						next_payment: c.next_payment ? c.next_payment.split('T')[0] : '',
						notice_months: c.notice_months ? String(c.notice_months) : '',
						logo: c.logo || '',
						url: c.url || '',
						details: c.details || '',
						status: c.status || 'active',
						attributes: (c.attributes || []).map((a) => ({ ...a })),
					}
					// Anhänge (Phase N): Liste des Vertrags laden.
					try {
						const res = await api.listAttachments(currentId)
						if (!cancelled) attachments = (res && res.attachments) || []
					} catch {
						if (!cancelled) attachments = []
					}
					// Duplikat-Hinweis (andere aktive Verträge mit gleichem Attribut).
					try {
						const dup = await api.contractDuplicates(currentId)
						if (!cancelled) duplicates = (dup && dup.matches) || []
					} catch {
						duplicates = []
					}
				} else if (!cancelled) {
					// Neuer Vertrag: Formular zurücksetzen.
					form = {
						name: '',
						category: '',
						provider: '',
						cost: 0,
						cycle: 'monatlich',
						next_payment: '',
						notice_months: '',
						logo: '',
						url: '',
						details: '',
						status: 'active',
						attributes: [],
					}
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

	async function submit(e) {
		e.preventDefault()
		error = ''
		submitting = true
		try {
			const payload = {
				...form,
				cost: parseFloat(form.cost) || 0,
				// Leer/ungültig → 0 = keine Kündigungsfrist (REQ-105).
				notice_months: parseInt(form.notice_months, 10) || 0,
				next_payment: form.next_payment || null,
				// Unvollständig angelegte, leere Zeilen verwerfen; halb ausgefüllte
				// Zeilen gehen raus und werden vom Backend validiert (hilfreiche Fehler).
				attributes: form.attributes.filter(
					(a) => a.key.trim() !== '' || a.value.trim() !== ''
				),
			}
			// effectiveId: Route-ID oder die ID eines gerade angelegten Vertrags
			// (dann aktualisieren statt einen zweiten Vertrag anzulegen).
			if (effectiveId) {
				await api.updateContract(effectiveId, payload)
				// Direkt editierbarer View: nach dem Speichern auf dem Formular
				// bleiben (kurzes Feedback), nicht navigieren.
				justSaved = true
				setTimeout(() => (justSaved = false), 2000)
			} else {
				const created = await api.createContract(payload)
				createdId = created.id
				// Vorher gewählte Dateien (REQ-119): jetzt da die ID existiert,
				// automatisch hochladen. Fehlt der Upload, bleiben wir stehen —
				// der Vertrag ist gespeichert, der Nutzer kann es wiederholen.
				if (selectedFiles.length > 0) {
					const files = selectedFiles
					const ok = await uploadTo(created.id, files)
					if (!ok) return
					selectedFiles = []
				}
				navigate('/contract/' + created.id)
			}
		} catch (err) {
			error = err.message
		} finally {
			submitting = false
		}
	}

	function cancel() {
		navigate('/')
	}

	async function del() {
		const label = form.name || 'Diesen Vertrag'
		if (!confirm(`"${label}" wirklich löschen?`)) return
		try {
			await api.deleteContract(id)
			navigate('/')
		} catch (err) {
			error = err.message
		}
	}
</script>

<section class="form-view">
	<div class="header-row">
		<button class="back" onclick={cancel}>← Zurück</button>
		<h2>{id ? (loading ? 'Lädt …' : form.name || 'Vertrag') : 'Neuer Vertrag'}</h2>
		{#if id}
			<button class="delete-icon" onclick={del} title="Vertrag löschen" aria-label="Vertrag löschen">
				🗑
			</button>
		{/if}
	</div>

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

			<label>
				Kündigungsfrist (Monate)
				<input
					type="number"
					bind:value={form.notice_months}
					min="1"
					max="24"
					placeholder="0 = keine Frist"
				/>
				{#if deadlinePreview}
					<span class="muted small">
						kündbar bis: {formatDate(deadlinePreview)}
						(= nächste Fälligkeit − Frist)
					</span>
				{/if}
			</label>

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

			<label>
				Website-URL
				<input type="url" bind:value={form.url} placeholder="https://…" />
			</label>

			<div class="details-field">
				<span class="details-title">Details (Markdown)</span>
				<MarkdownEditor bind:value={form.details} />
			</div>

			<div class="attach-field">
				<span class="attach-title">📎 Anhänge</span>
				{#if !effectiveId}
					<p class="muted small attach-hint">
						Erst speichern, dann Anhänge anhängen. Bereits gewählte Dateien werden
						nach dem Speichern automatisch hochgeladen.
					</p>
				{/if}

				{#if attachments.length > 0}
					<ul class="attach-list">
						{#each attachments as a (a.id)}
							<li class="attach-row">
								<span class="attach-name" title={a.filename}>📎 {a.filename}</span>
								<span class="muted small">{formatFileSize(a.size)}</span>
								<button
									type="button"
									class="attach-btn"
									onclick={() => download(a)}
									title="Herunterladen"
								>
									⬇
								</button>
								<button
									type="button"
									class="attach-btn attach-del"
									onclick={() => removeAttachment(a)}
									title="Löschen"
								>
									×
								</button>
							</li>
						{/each}
					</ul>
				{/if}

				<div class="attach-upload">
					<input type="file" multiple onchange={onFilePick} />
					{#if selectedFiles.length > 0}
						<span class="muted small attach-selected">
							{#if effectiveId}
								Gewählt: {selectedFiles.map((f) => f.name).join(', ')}
							{:else}
								Wird nach dem Speichern hochgeladen:
								{selectedFiles.map((f) => f.name).join(', ')}
							{/if}
						</span>
					{/if}
					{#if effectiveId}
						<button
							type="button"
							class="attach-upload-btn"
							onclick={uploadSelected}
							disabled={uploading || selectedFiles.length === 0}
						>
							{uploading ? 'Lädt hoch …' : 'Hochladen'}
						</button>
					{:else}
						<button type="button" class="attach-upload-btn" disabled title="Erst speichern">
							Hochladen
						</button>
					{/if}
				</div>
			</div>

			{#if error}
				<p class="error">{error}</p>
			{/if}

			<div class="actions">
				<button type="submit" disabled={submitting}>
					{submitting
						? 'Speichert …'
						: justSaved
							? '✓ Gespeichert'
							: effectiveId
								? 'Aktualisieren'
								: 'Anlegen'}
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
	.header-row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-bottom: 1rem;
	}
	.back {
		border: none;
		background: transparent;
		color: var(--accent);
		cursor: pointer;
		font-size: 0.95rem;
		padding: 0;
		flex-shrink: 0;
	}
	.header-row h2 {
		margin: 0;
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 1.3rem;
	}
	/* Dezentles Löschen (J-01): keine prominente Fläche, erst bei Hover rot */
	.delete-icon {
		border: none;
		background: transparent;
		color: var(--muted);
		font-size: 1.1rem;
		cursor: pointer;
		padding: 0.25rem 0.5rem;
		border-radius: 8px;
		flex-shrink: 0;
	}
	.delete-icon:hover {
		color: var(--danger);
		background: rgba(244, 67, 54, 0.1);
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
	.details-field {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
	}
	.details-title {
		font-size: 0.9rem;
		color: var(--muted);
	}
	.duplicates {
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
	/* ---- Anhänge (Phase N, REQ-119) ---- */
	.attach-field {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	.attach-title {
		font-size: 0.9rem;
		color: var(--muted);
	}
	.attach-hint {
		margin: 0;
	}
	.attach-list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 0.35rem;
	}
	.attach-row {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		padding: 0.4rem 0.6rem;
		border-radius: 8px;
		border: 1px solid var(--border);
		background: var(--card);
	}
	.attach-name {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.9rem;
	}
	.attach-btn {
		border: none;
		background: transparent;
		color: var(--accent);
		font-size: 1rem;
		line-height: 1;
		cursor: pointer;
		padding: 0.2rem 0.45rem;
		border-radius: 6px;
		flex-shrink: 0;
	}
	.attach-btn:hover {
		background: rgba(0, 0, 0, 0.06);
	}
	.attach-del {
		color: var(--danger);
		font-size: 1.2rem;
	}
	.attach-upload {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	.attach-upload input[type='file'] {
		font-size: 0.85rem;
		padding: 0.3rem;
		max-width: 100%;
	}
	.attach-selected {
		flex-basis: 100%;
	}
	.attach-upload-btn {
		padding: 0.4rem 0.8rem;
		border-radius: 8px;
		border: 1px dashed var(--border);
		background: transparent;
		color: var(--accent);
		cursor: pointer;
		font-size: 0.9rem;
	}
	.attach-upload-btn:disabled {
		opacity: 0.5;
		cursor: default;
	}
</style>