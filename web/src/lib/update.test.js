// Unit-Tests für update.js — Node-Built-in-Testrunner (keine externen Deps).
// Start: npm test  (node --test src/lib/)
//
// focus: pickApkAsset (F-04) — findet das APK-Asset in einer GitHub-Release
// und liefert Name + Download-URL. compareVersions bleibt als Regression drin.

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { compareVersions, pickApkAsset, fetchLatestRelease } from './update.js'

test('compareVersions: numerischer Segment-Vergleich', () => {
	assert.ok(compareVersions('1.10.0', '1.9.0') > 0, '1.10.0 > 1.9.0')
	assert.equal(compareVersions('1.3.0', '1.3.0'), 0)
	assert.ok(compareVersions('v1.4.0', '1.3.1') > 0, 'v-Prefix wird ignoriert')
	assert.ok(compareVersions('1.3', '1.3.1') < 0, 'fehlende Segmente = 0')
})

test('pickApkAsset: findet .apk und liefert Name + Download-URL', () => {
	const assets = [
		{ name: 'SourceCode.zip', browser_download_url: 'https://example/x.zip' },
		{ name: 'PactVault-1.4.0-debug.apk', browser_download_url: 'https://example/app.apk' },
	]
	assert.deepEqual(pickApkAsset(assets), {
		name: 'PactVault-1.4.0-debug.apk',
		url: 'https://example/app.apk',
	})
})

test('pickApkAsset: bevorzugt PactVault-APK bei mehreren .apk', () => {
	const assets = [
		{ name: 'other-1.0.0.apk', browser_download_url: 'https://example/other.apk' },
		{ name: 'PactVault-1.4.0-debug.apk', browser_download_url: 'https://example/app.apk' },
	]
	assert.equal(pickApkAsset(assets).name, 'PactVault-1.4.0-debug.apk')
})

test('pickApkAsset: kein .apk → null', () => {
	assert.equal(pickApkAsset([{ name: 'a.zip', browser_download_url: 'u' }]), null)
	assert.equal(pickApkAsset([]), null)
	assert.equal(pickApkAsset(null), null)
	assert.equal(pickApkAsset(undefined), null)
})

test('pickApkAsset: Asset ohne Download-URL wird ignoriert', () => {
	const assets = [{ name: 'PactVault-1.0.0.apk' }] // kein browser_download_url
	assert.equal(pickApkAsset(assets), null)
})

test('fetchLatestRelease: extrahiert apkUrl/apkName aus GitHub-Release', async () => {
	const originalFetch = globalThis.fetch
	globalThis.fetch = async () => ({
		ok: true,
		json: async () => ({
			tag_name: 'v1.4.0',
			html_url: 'https://github.com/steuerlexi/pactvault/releases/tag/v1.4.0',
			published_at: '2026-12-31T00:00:00Z',
			assets: [
				{ name: 'SourceCode.zip', browser_download_url: 'https://github.com/x.zip' },
				{
					name: 'PactVault-1.4.0-debug.apk',
					browser_download_url: 'https://github.com/app.apk',
				},
			],
		}),
	})
	try {
		const r = await fetchLatestRelease()
		assert.equal(r.version, '1.4.0')
		assert.equal(r.apkName, 'PactVault-1.4.0-debug.apk')
		assert.equal(r.apkUrl, 'https://github.com/app.apk')
	} finally {
		globalThis.fetch = originalFetch
	}
})

test('fetchLatestRelease: Fehler (offline) → null, wirft nie', async () => {
	const originalFetch = globalThis.fetch
	globalThis.fetch = async () => {
		throw new Error('network down')
	}
	try {
		const r = await fetchLatestRelease()
		assert.equal(r, null)
	} finally {
		globalThis.fetch = originalFetch
	}
})