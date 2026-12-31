// Einfaller Client-Router auf Hash-Basis (design §11).
// Hash-Routing vermeidet Server-Rewrites und funktioniert mit dem
// eingebetteten SPA-Fallback.

import { writable } from 'svelte/store'

/** Parst window.location.hash in { path, query, raw }. */
function parse() {
	const raw = window.location.hash.replace(/^#/, '') || '/'
	const [path, queryStr] = raw.split('?')
	const query = Object.fromEntries(new URLSearchParams(queryStr || ''))
	return { path: path || '/', query, raw }
}

/** Svelte-Store mit der aktuellen Route. */
export const route = writable(parse())

/** Navigiert zu einem Pfad (setzt window.location.hash). */
export function navigate(path) {
	window.location.hash = path
}

window.addEventListener('hashchange', () => route.set(parse()))

/**
 * Extrahiert einen Pfad-Parameter, z.B. contractId('/contract/42') → '42'.
 * Liefert null, wenn das Präfix nicht passt.
 */
export function param(path, prefix) {
	if (path.startsWith(prefix)) {
		const v = path.slice(prefix.length)
		return v ? decodeURIComponent(v) : null
	}
	return null
}