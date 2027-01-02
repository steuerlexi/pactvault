// Formatierungs-Helfer für Anzeige (Kosten, Datum, Zyklus, Status).

const EUR = new Intl.NumberFormat('de-DE', { style: 'currency', currency: 'EUR' })

/** Formatiert einen Betrag als EUR-String. */
export function formatCost(value) {
	return EUR.format(value ?? 0)
}

/** Zyklus → deutscher Leseform. */
export function cycleLabel(cycle) {
	switch (cycle) {
		case 'monatlich':
			return 'mtlich'
		case 'vierteljaehrlich':
			return 'qrtlich'
		case 'halbjahrlich':
			return 'hljhrlich'
		case 'jaehrlich':
			return 'jhrlich'
		default:
			return cycle
	}
}

/** Zyklus → normierte Monatskosten. */
export function monthlyCost(cost, cycle) {
	switch (cycle) {
		case 'vierteljaehrlich':
			return cost / 3
		case 'halbjahrlich':
			return cost / 6
		case 'jaehrlich':
			return cost / 12
		default:
			return cost
	}
}

/** ISO-Datum → deutsches Datum (oder „—"). */
export function formatDate(iso) {
	if (!iso) return '—'
	const d = new Date(iso)
	if (Number.isNaN(d.getTime())) return '—'
	return d.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

/** Status → deutscher Leseform. */
export function statusLabel(status) {
	switch (status) {
		case 'active':
			return 'aktiv'
		case 'cancelled':
			return 'gekündigt'
		case 'pending':
			return 'ausstehend'
		default:
			return status
	}
}

/** Erstbuchstabe (für Avatar-Fallback). */
export function initial(name) {
	return (name || '?').trim().charAt(0).toUpperCase()
}

/** Attributwert typgerecht lesbar formatieren (Text/Zahl/Datum). */
export function formatAttrValue(a) {
	if (!a) return ''
	if (a.type === 'number') {
		const n = parseFloat(a.value)
		return Number.isNaN(n) ? a.value : new Intl.NumberFormat('de-DE').format(n)
	}
	if (a.type === 'date') {
		return formatDate(a.value)
	}
	return a.value
}

/**
 * Kündigungs-Deadline (REQ-106): next_payment − months. Reine Funktion mit
 * derselben Monats-Subtraktions-Semantik wie Go's time.AddDate: Tages-
 * Überlauf normalisiert (2026-02-31 → 2026-03-03, Schaltjahr korrekt),
 * kein Clamping. null, wenn Frist/Datum fehlen oder ungültig sind.
 */
export function cancellationDeadline(nextPayment, months) {
	if (!nextPayment || !months || months <= 0) return null
	const d = new Date(nextPayment)
	if (Number.isNaN(d.getTime())) return null
	// Date.UTC normalisiert Tages-Überlauf exakt wie Go's AddDate
	// (Monats-Index darf negativ werden → Jahres-Übertrag).
	return new Date(
		Date.UTC(d.getUTCFullYear(), d.getUTCMonth() - months, d.getUTCDate())
	)
}

/**
 * Dateigrößelesung für Anhänge (Phase N): B / KB / MB, deutscher Komma-
 * Strich. KB ohne Nachkommastelle, MB mit einer. null/undefined → "".
 */
export function formatFileSize(bytes) {
	if (bytes == null) return ''
	if (bytes < 1024) return `${bytes} B`
	if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`
	return `${(bytes / (1024 * 1024)).toFixed(1).replace('.', ',')} MB`
}