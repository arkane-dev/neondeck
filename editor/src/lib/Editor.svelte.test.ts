// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { EditorView } from '@codemirror/view';
import Editor from './Editor.svelte';

// jsdom has no layout. CodeMirror asks for these while it measures.
Range.prototype.getClientRects = () => ({ length: 0, item: () => null, [Symbol.iterator]: [][Symbol.iterator] }) as unknown as DOMRectList;
Range.prototype.getBoundingClientRect = () => new DOMRect();

function setup(props: Record<string, unknown>) {
	const target = document.createElement('div');
	document.body.appendChild(target);
	const c = mount(Editor, { target, props });
	flushSync();
	const view = EditorView.findFromDOM(target.querySelector('.cm-editor') as HTMLElement)!;
	return { target, c, view };
}

describe('Editor', () => {
	it('shows the text with its label and language', () => {
		const { target, c } = setup({ value: 'x = 1\n', filename: 'a.py', label: 'a.py' });
		expect(target.querySelector('.cm-content')?.getAttribute('aria-label')).toBe('a.py');
		expect(target.querySelector('.cm-content')?.textContent).toContain('x = 1');
		expect(target.querySelector('.nd-editor')?.getAttribute('data-language')).toBe('python');
		unmount(c);
	});

	it('reports edits, and Mod-s saves the current text', () => {
		const onchange = vi.fn(), onsave = vi.fn();
		const { c, view } = setup({ value: 'a', filename: 'n.md', onchange, onsave });
		view.dispatch({ changes: { from: 1, insert: 'bc' } });
		expect(onchange).toHaveBeenLastCalledWith('abc');
		view.contentDOM.dispatchEvent(new KeyboardEvent('keydown', { key: 's', ctrlKey: true, bubbles: true }));
		expect(onsave).toHaveBeenCalledWith('abc');
		unmount(c);
	});

	it('an outside change keeps the cursor, clamped to the new text', () => {
		const props = $state({ value: 'line one\nline two\n' });
		const target = document.createElement('div');
		document.body.appendChild(target);
		const c = mount(Editor, { target, props });
		flushSync();
		const view = EditorView.findFromDOM(target.querySelector('.cm-editor') as HTMLElement)!;
		view.dispatch({ selection: { anchor: 12 } });
		props.value = 'line one\nline 2 changed\n';
		flushSync();
		expect(view.state.doc.toString()).toBe('line one\nline 2 changed\n');
		expect(view.state.selection.main.anchor).toBe(12);
		props.value = 'short';
		flushSync();
		expect(view.state.selection.main.anchor).toBe(5);
		unmount(c);
	});

	it('read-only blocks typing', () => {
		const { c, view } = setup({ value: 'fixed', readonly: true });
		expect(view.state.readOnly).toBe(true);
		unmount(c);
	});

	it('the text is in the tab order, for a sideways scroll by keyboard', () => {
		const { c, view } = setup({ value: 'x'.repeat(500), readonly: true });
		expect(view.contentDOM.getAttribute('tabindex')).toBe('0');
		expect(view.contentDOM.getAttribute('aria-label')).toBeTruthy();
		unmount(c);
	});
});
