<!-- Editor: CodeMirror 6 in the NEONDECK look. Bind `value`; the language follows `filename`
     (or `language`). Ctrl/Cmd+S calls onsave. Undo, search (Ctrl+F), bracket matching, folding,
     auto-indent and closing brackets are on. -->
<script lang="ts">
	import { onDestroy, onMount } from 'svelte';
	import { Compartment, EditorState, type Extension } from '@codemirror/state';
	import {
		EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter, drawSelection,
		dropCursor, rectangularSelection, crosshairCursor, highlightSpecialChars
	} from '@codemirror/view';
	import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
	import { bracketMatching, foldGutter, foldKeymap, indentOnInput, indentUnit } from '@codemirror/language';
	import { closeBrackets, closeBracketsKeymap, autocompletion, completionKeymap } from '@codemirror/autocomplete';
	import { highlightSelectionMatches, search, searchKeymap } from '@codemirror/search';
	import { neondeck } from './theme.js';
	import { language as byId, languageFor } from './languages.js';

	interface Props {
		value?: string;
		/** Picks the language by extension or name: train.py, main.tex, Dockerfile. */
		filename?: string;
		/** A language id instead of a file name: python, latex, markdown, … */
		language?: string;
		readonly?: boolean;
		/** Soft-wrap long lines. On by default for prose (Markdown, LaTeX). */
		wrap?: boolean;
		tabSize?: number;
		/** The accessible name of the text area. */
		label?: string;
		onsave?: (value: string) => void;
		onchange?: (value: string) => void;
		/** The live view, for callers that need CodeMirror itself. */
		view?: EditorView | null;
		/** More CodeMirror extensions, such as a language server client. Can change while open. */
		extensions?: Extension;
	}

	let {
		value = $bindable(''),
		filename = '',
		language = '',
		readonly = false,
		wrap,
		tabSize = 4,
		label = 'Code editor',
		onsave,
		onchange,
		view = $bindable(null),
		extensions = []
	}: Props = $props();

	let host: HTMLDivElement;
	const lang = new Compartment();
	const ro = new Compartment();
	const wrapping = new Compartment();
	const tabs = new Compartment();
	const aria = new Compartment();
	const extra = new Compartment();
	let loading = 0;

	const current = $derived(language ? byId(language) : languageFor(filename));
	const prose = $derived(current.id === 'markdown' || current.id === 'latex' || current.id === 'text');

	// The text is focusable already, as contenteditable. tabindex says so outright, so checkers
	// such as axe count the scrolling area as reachable by keyboard (scrollable-region-focusable).
	// The tab order doesn't change.
	const contentAttrs = (l: string) => EditorView.contentAttributes.of({ 'aria-label': l, tabindex: '0' });

	function setup(): Extension[] {
		return [
			lineNumbers(), highlightActiveLineGutter(), highlightSpecialChars(), history(), foldGutter(), drawSelection(),
			dropCursor(), EditorState.allowMultipleSelections.of(true), indentOnInput(), bracketMatching(), closeBrackets(),
			autocompletion(), rectangularSelection(), crosshairCursor(), highlightActiveLine(), highlightSelectionMatches(),
			search({ top: false }),
			keymap.of([
				{ key: 'Mod-s', preventDefault: true, run: (v) => (onsave?.(v.state.doc.toString()), true) },
				...closeBracketsKeymap, ...defaultKeymap, ...searchKeymap, ...historyKeymap, ...foldKeymap, ...completionKeymap,
				indentWithTab
			]),
			neondeck,
			lang.of([]),
			ro.of(EditorState.readOnly.of(readonly)),
			wrapping.of(wrap ?? prose ? EditorView.lineWrapping : []),
			tabs.of([EditorState.tabSize.of(tabSize), indentUnit.of(' '.repeat(tabSize))]),
			aria.of(contentAttrs(label)),
			extra.of(extensions),
			EditorView.updateListener.of((u) => {
				if (!u.docChanged) return;
				const text = u.state.doc.toString();
				value = text;
				onchange?.(text);
			})
		];
	}

	async function loadLanguage(id: string) {
		const ticket = ++loading;
		const ext = await byId(id).load();
		if (ticket === loading && view) view.dispatch({ effects: lang.reconfigure(ext) });
	}

	onMount(() => {
		view = new EditorView({ parent: host, state: EditorState.create({ doc: value, extensions: setup() }) });
		loadLanguage(current.id);
	});
	onDestroy(() => view?.destroy());

	// Outside changes to `value` (a file reloaded, a revert) replace the text. The cursor and
	// scroll stay where they were, as far as the new text allows.
	$effect(() => {
		const v = value;
		if (view && v !== view.state.doc.toString()) {
			const sel = view.state.selection.main;
			const top = view.scrollDOM.scrollTop;
			view.dispatch({
				changes: { from: 0, to: view.state.doc.length, insert: v },
				selection: { anchor: Math.min(sel.anchor, v.length), head: Math.min(sel.head, v.length) }
			});
			view.scrollDOM.scrollTop = top;
		}
	});
	$effect(() => {
		const id = current.id;
		if (view) loadLanguage(id);
	});
	let shownExtensions: Extension = extensions;
	$effect(() => {
		const x = extensions;
		if (view && x !== shownExtensions) {
			shownExtensions = x;
			view.dispatch({ effects: extra.reconfigure(x) });
		}
	});
	$effect(() => {
		const r = readonly, w = wrap ?? prose, n = tabSize, l = label;
		view?.dispatch({
			effects: [
				ro.reconfigure(EditorState.readOnly.of(r)),
				wrapping.reconfigure(w ? EditorView.lineWrapping : []),
				tabs.reconfigure([EditorState.tabSize.of(n), indentUnit.of(' '.repeat(n))]),
				aria.reconfigure(contentAttrs(l))
			]
		});
	});
</script>

<div class="nd-editor" bind:this={host} data-language={current.id}></div>

<style>
	.nd-editor { height: 100%; min-height: 8rem; }
	.nd-editor :global(.cm-editor) { height: 100%; }
</style>
