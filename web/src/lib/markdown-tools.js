// Reine Helfer für den Markdown-Editor (Toolbar-Transformationen).
// Bewusst pure Funktionen (keine DOM-/Svelte-Abhängigkeit), damit sie mit
// node --test unit-testbar sind. Die Komponente MarkdownEditor.svelte nutzt
// sie und setzt das Ergebnis in die Textarea-Selection.

/**
 * Wrappt die Auswahl mit einem Marker (z. B. ** für Fett). Leere Auswahl →
 * Marker werden eingefügt, Cursor landet dazwischen.
 * @returns {{value:string, selStart:number, selEnd:number}}
 */
export function wrapSelection(value, start, end, before, after = before) {
	const selected = value.slice(start, end)
	const inserted = before + selected + after
	return {
		value: value.slice(0, start) + inserted + value.slice(end),
		selStart: start + before.length,
		selEnd: start + before.length + selected.length,
	}
}

/**
 * Setzt einen Präfix (z. B. „## " oder „- ") vor jede betroffene Zeile.
 * Zeilen, die den Präfix schon haben, bleiben unverändert (kein Doppel-Präfix).
 * @returns {{value:string, selStart:number, selEnd:number}}
 */
export function prefixLines(value, start, end, prefix) {
	const lineStart = value.lastIndexOf('\n', start - 1) + 1
	const nl = value.indexOf('\n', end)
	const lineEnd = nl === -1 ? value.length : nl
	const block = value.slice(lineStart, lineEnd)
	const prefixed = block
		.split('\n')
		.map((l) => (l.startsWith(prefix) ? l : prefix + l))
		.join('\n')
	return {
		value: value.slice(0, lineStart) + prefixed + value.slice(lineEnd),
		selStart: lineStart,
		selEnd: lineStart + prefixed.length,
	}
}

/**
 * Fügt einen Markdown-Link ein: [Text](url).
 * @returns {{value:string, selStart:number, selEnd:number}}
 */
export function insertLink(value, start, end) {
	const selected = value.slice(start, end) || 'Text'
	const inserted = `[${selected}](https://)`
	return {
		value: value.slice(0, start) + inserted + value.slice(end),
		selStart: start + selected.length + 3, // Cursor auf die url-Klammer
		selEnd: start + inserted.length - 1,
	}
}