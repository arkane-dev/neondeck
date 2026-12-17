// The NEONDECK editor look. Chrome uses the --nd-* tokens, so an accent change applies at once.
// Syntax colours are fixed values from the Markdown package's code theme, each at least 4.5:1
// on the editor background (#03040c), checked by theme.test.ts.
import { EditorView } from '@codemirror/view';
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language';
import { tags as t } from '@lezer/highlight';

export const BACKGROUND = '#03040c';
export const SYNTAX = {
	text: '#ecebff',
	comment: '#8885b9',
	keyword: '#ff2bd6',
	string: '#3ff0b8',
	number: '#f6bd6a',
	func: '#22f2f7',
	type: '#a66bff',
	tag: '#ff5fb4',
	attribute: '#f5ec58',
	punctuation: '#a49fd9',
	invalid: '#ff3b52'
} as const;

export const neondeckTheme = EditorView.theme(
	{
		'&': {
			color: SYNTAX.text,
			backgroundColor: `var(--nd-void, ${BACKGROUND})`,
			fontSize: 'var(--nd-text-sm, 0.875rem)',
			height: '100%',
			border: '1px solid var(--nd-line, #2a2950)'
		},
		'&.cm-focused': { outline: '1px solid var(--nd-accent, #ff2bd6)', outlineOffset: '-1px' },
		'.cm-scroller': { fontFamily: 'var(--nd-font-mono, ui-monospace, monospace)', lineHeight: '1.6' },
		'.cm-content': { caretColor: 'var(--nd-accent, #ff2bd6)', padding: '0.5rem 0' },
		'.cm-cursor, .cm-dropCursor': { borderLeftColor: 'var(--nd-accent, #ff2bd6)', borderLeftWidth: '2px' },
		'&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, ::selection': {
			backgroundColor: 'rgb(255 43 214 / 0.28)'
		},
		'.cm-activeLine': { backgroundColor: 'rgb(255 255 255 / 0.035)' },
		'.cm-gutters': {
			backgroundColor: `var(--nd-void, ${BACKGROUND})`,
			color: 'var(--nd-text-mute, #8885b9)',
			border: 'none',
			borderRight: '1px solid var(--nd-line, #2a2950)'
		},
		'.cm-activeLineGutter': { backgroundColor: 'transparent', color: 'var(--nd-text, #ecebff)' },
		'.cm-foldPlaceholder': { backgroundColor: 'transparent', border: '1px solid var(--nd-line, #2a2950)', color: SYNTAX.comment },
		'.cm-matchingBracket, &.cm-focused .cm-matchingBracket': { backgroundColor: 'rgb(34 242 247 / 0.18)', outline: '1px solid rgb(34 242 247 / 0.5)' },
		'.cm-searchMatch': { backgroundColor: 'rgb(245 236 88 / 0.22)', outline: '1px solid rgb(245 236 88 / 0.5)' },
		'.cm-searchMatch.cm-searchMatch-selected': { backgroundColor: 'rgb(255 43 214 / 0.35)' },
		'.cm-selectionMatch': { backgroundColor: 'rgb(166 107 255 / 0.22)' },
		'.cm-panels': { backgroundColor: 'var(--nd-panel, #0c0f26)', color: SYNTAX.text },
		'.cm-panels.cm-panels-bottom': { borderTop: '1px solid var(--nd-line, #2a2950)' },
		'.cm-panel input, .cm-panel button': { fontFamily: 'inherit', fontSize: 'inherit' },
		'.cm-textfield': { backgroundColor: BACKGROUND, border: '1px solid var(--nd-line, #2a2950)', color: SYNTAX.text },
		'.cm-button': { backgroundImage: 'none', backgroundColor: 'transparent', border: '1px solid var(--nd-accent, #ff2bd6)', color: SYNTAX.text },
		'.cm-tooltip': { backgroundColor: 'var(--nd-panel, #0c0f26)', border: '1px solid var(--nd-line, #2a2950)', color: SYNTAX.text },
		'.cm-tooltip-autocomplete > ul > li[aria-selected]': { backgroundColor: 'rgb(255 43 214 / 0.3)', color: SYNTAX.text },
		// Panel close buttons (search, problems) are tiny by default: WCAG 2.2 wants 24px targets.
		'.cm-panel button[name=close], .cm-panel.cm-panel-lint button[name=close], .cm-panel.cm-search button[name=close]': {
			minWidth: '24px', minHeight: '24px', lineHeight: '24px', fontSize: '18px', padding: 0, top: '2px', right: '4px',
			color: SYNTAX.text, cursor: 'pointer'
		},
		// Leave the close button room in the problems list.
		'.cm-panel.cm-panel-lint ul': { marginRight: '32px' },
		'.cm-panel.cm-panel-lint ul [aria-selected], .cm-panel.cm-panel-lint ul:focus [aria-selected]': {
			backgroundColor: 'rgb(255 43 214 / 0.3)', color: SYNTAX.text
		}
	},
	{ dark: true }
);

export const neondeckHighlight = HighlightStyle.define([
	{ tag: [t.comment, t.lineComment, t.blockComment, t.docComment], color: SYNTAX.comment, fontStyle: 'italic' },
	{ tag: [t.keyword, t.controlKeyword, t.definitionKeyword, t.moduleKeyword, t.operatorKeyword, t.self, t.null], color: SYNTAX.keyword },
	{ tag: [t.string, t.special(t.string), t.regexp, t.character], color: SYNTAX.string },
	{ tag: [t.number, t.bool, t.atom, t.constant(t.name)], color: SYNTAX.number },
	{ tag: [t.function(t.variableName), t.function(t.propertyName), t.macroName], color: SYNTAX.func },
	{ tag: [t.typeName, t.className, t.namespace, t.definition(t.typeName)], color: SYNTAX.type },
	{ tag: [t.tagName, t.angleBracket], color: SYNTAX.tag },
	{ tag: [t.attributeName, t.propertyName, t.labelName], color: SYNTAX.attribute },
	{ tag: [t.punctuation, t.bracket, t.operator, t.separator, t.derefOperator], color: SYNTAX.punctuation },
	{ tag: t.heading, color: SYNTAX.keyword, fontWeight: 'bold' },
	{ tag: [t.emphasis], fontStyle: 'italic' },
	{ tag: [t.strong], fontWeight: 'bold' },
	{ tag: t.link, color: SYNTAX.func, textDecoration: 'underline' },
	{ tag: [t.url], color: SYNTAX.func },
	{ tag: [t.inserted], color: SYNTAX.string },
	{ tag: [t.deleted, t.invalid], color: SYNTAX.invalid },
	{ tag: [t.meta, t.processingInstruction], color: SYNTAX.attribute },
	{ tag: [t.quote], color: SYNTAX.comment }
]);

export const neondeck = [neondeckTheme, syntaxHighlighting(neondeckHighlight)];
