// $…$ and $$…$$ as marked extensions. Being tokens, they never touch code spans or code blocks,
// and Markdown can't mangle the underscores and asterisks inside them.
import katex from 'katex';
import type { TokenizerAndRendererExtension } from 'marked';

const tex = (s: string, display: boolean) =>
	katex.renderToString(s.trim(), { displayMode: display, throwOnError: false, output: 'htmlAndMathml', strict: false, trust: false });

const BLOCK = /^\$\$([\s\S]+?)\$\$[ \t]*(?:\n|$)/;
// Inline: no space just inside the dollars, and no digit or word right after, so "$5 and $10" stays text.
const INLINE = /^\$\$([\s\S]+?)\$\$|^\$(?!\s)((?:\\\$|[^$\n])+?)(?<!\s)\$(?![\w$])/;

/** Where the next inline maths may start: a $ not escaped and not inside a word. */
function start(src: string): number | undefined {
	for (let i = src.indexOf('$'); i !== -1; i = src.indexOf('$', i + 1)) {
		if (i === 0 || !/[\\\w]/.test(src[i - 1])) return i;
	}
	return undefined;
}

export const mathBlock: TokenizerAndRendererExtension = {
	name: 'mathBlock',
	level: 'block',
	start: (src) => src.match(/^\$\$/m)?.index,
	tokenizer(src) {
		const m = BLOCK.exec(src);
		if (m) return { type: 'mathBlock', raw: m[0], text: m[1] };
	},
	renderer: (t) => `<div class="math-display">${tex(t.text, true)}</div>\n`
};

export const mathInline: TokenizerAndRendererExtension = {
	name: 'mathInline',
	level: 'inline',
	start,
	tokenizer(src) {
		const m = INLINE.exec(src);
		if (m) return { type: 'mathInline', raw: m[0], text: m[1] ?? m[2], display: !!m[1] };
	},
	renderer: (t) => tex(t.text, t.display)
};
