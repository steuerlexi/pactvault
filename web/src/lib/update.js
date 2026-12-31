// Update-Check gegen die GitHub-Releases des öffentlichen Repo
// (steuerlexi/pactvault ist public — keine Token nötig, CORS wird von
// api.github.com mit Allow-Origin:* beantwortet).
//
// Design (Story F-03): reiner „Check + Hinweis" — die App öffnet die
// Release-Seite zum Download, installiert selbst nichts.

import { APP_VERSION } from './version.js'

const REPO = 'steuerlexi/pactvault'
const API_URL = `https://api.github.com/repos/${REPO}/releases/latest`

const CHECK_KEY = 'pactvault-update-check'
const DISMISS_KEY = 'pactvault-update-dismissed'

// Auto-Check höchstens alle 6 Stunden (schont das GitHub-Rate-Limit:
// 60 Requests/h pro IP ohne Token).
const CHECK_INTERVAL_MS = 6 * 60 * 60 * 1000

/**
 * Vergleicht zwei Versionsstrings ("1.0.2" oder "v1.0.2").
 * Liefert >0 wenn a neuer als b ist, <0 wenn älter, 0 wenn gleich.
 * Numerischer Segment-Vergleich (1.10.0 > 1.9.0), fehlende Segmente = 0.
 */
export function compareVersions(a, b) {
	const pa = String(a)
		.replace(/^v/i, '')
		.split('.')
		.map((n) => parseInt(n, 10) || 0)
	const pb = String(b)
		.replace(/^v/i, '')
		.split('.')
		.map((n) => parseInt(n, 10) || 0)
	for (let i = 0; i < Math.max(pa.length, pb.length); i++) {
		const diff = (pa[i] || 0) - (pb[i] || 0)
		if (diff !== 0) return diff
	}
	return 0
}

/**
 * Sucht das APK-Asset in einer GitHub-Release-Asset-Liste.
 * Liefert { name, url } oder null. Matches sind Dateien mit Endung .apk
 * (case-insensitiv) mit Download-URL; bei mehreren wird einen Name mit
 * „PactVault" bevorzugt.
 * @param {Array<{name?:string, browser_download_url?:string}>} assets
 * @returns {{name:string, url:string}|null}
 */
export function pickApkAsset(assets) {
	if (!Array.isArray(assets)) return null
	const apks = assets.filter(
		(a) =>
			a &&
			typeof a.name === 'string' &&
			a.name.toLowerCase().endsWith('.apk') &&
			typeof a.browser_download_url === 'string' &&
			a.browser_download_url
	)
	if (apks.length === 0) return null
	const preferred = apks.find((a) => a.name.includes('PactVault'))
	const chosen = preferred || apks[0]
	return { name: chosen.name, url: chosen.browser_download_url }
}

/** Fragt das Latest Release ab. Liefert bei jedem Fehler null (wirft nie). */
export async function fetchLatestRelease() {
	try {
		const res = await fetch(API_URL, {
			headers: { Accept: 'application/vnd.github+json' },
		})
		if (!res.ok) return null
		const data = await res.json()
		if (!data || !data.tag_name || !data.html_url) return null
		const apk = pickApkAsset(data.assets)
		return {
			version: String(data.tag_name).replace(/^v/i, ''),
			url: data.html_url,
			publishedAt: data.published_at || '',
			apkName: apk ? apk.name : null,
			apkUrl: apk ? apk.url : null,
		}
	} catch {
		return null // offline, DNS, Rate-Limit … — App darf nie brechen
	}
}

function lsGet(key) {
	if (typeof localStorage === 'undefined') return null
	try {
		return localStorage.getItem(key)
	} catch {
		return null
	}
}

function lsSet(key, value) {
	if (typeof localStorage === 'undefined') return
	try {
		localStorage.setItem(key, value)
	} catch {
		/* z.B. Private-Mode — egal */
	}
}

function buildResult(release) {
	if (!release) return null
	return {
		hasUpdate: compareVersions(release.version, APP_VERSION) > 0,
		latest: release.version,
		url: release.url,
		publishedAt: release.publishedAt,
		apkName: release.apkName || null,
		apkUrl: release.apkUrl || null,
		dismissed: lsGet(DISMISS_KEY) === release.version,
	}
}

/**
 * Prüft auf eine neuere Version.
 * @param {boolean} force  true = immer frisch abfragen (Settings-Button),
 *                         sonst gedrosselt auf alle 6 h (Cache).
 * @returns {Promise<{hasUpdate,latest,url,publishedAt,dismissed}|null>}
 *          null nur wenn kein Cache und der Check fehlschlägt.
 */
export async function checkForUpdate({ force = false } = {}) {
	let cached = null
	const raw = lsGet(CHECK_KEY)
	if (raw) {
		try {
			cached = JSON.parse(raw)
		} catch {
			/* ignore */
		}
	}

	if (!force && cached && Date.now() - cached.ts < CHECK_INTERVAL_MS) {
		return buildResult(cached.release)
	}

	const release = await fetchLatestRelease()
	if (!release) {
		// Fehler: ggf. letzten bekannten Stand liefern, sonst null.
		return cached ? buildResult(cached.release) : null
	}
	lsSet(CHECK_KEY, JSON.stringify({ ts: Date.now(), release }))
	return buildResult(release)
}

/** Banner für diese Version nicht mehr zeigen. */
export function dismissUpdate(version) {
	lsSet(DISMISS_KEY, version)
}

/**
 * Öffnet eine externe URL im System-Browser bzw. neuem Tab.
 * Native (Android): Browser-Plugin (System-Browser) — lädt dort z. B. das APK
 * herunter. Web: neuer Tab.
 */
export async function openExternal(url) {
	if (
		typeof window !== 'undefined' &&
		window.Capacitor &&
		typeof window.Capacitor.isNativePlatform === 'function' &&
		window.Capacitor.isNativePlatform()
	) {
		const { Browser } = await import('@capacitor/browser')
		await Browser.open({ url })
		return
	}
	window.open(url, '_blank', 'noopener')
}

/** Öffnet die GitHub-Release-Seite (Kompatibilitäts-Alias für openExternal). */
export async function openRelease(url) {
	return openExternal(url)
}