// Markdown → HTML, with $maths$ (KaTeX) and highlighted code (Shiki, NEONDECK theme).
//
// Safe for untrusted text such as paper extracts and model output:
//   - raw HTML in the source is shown as text, never passed through;
//   - links and images keep only http(s), mailto, relative and #fragment targets;
//   - in a browser the result also goes through DOMPurify.
// Code languages load on first use, so a page only fetches the grammars it shows.
import DOMPurify from 'dompurify';
import { Marked, type MarkedExtension, type Token } from 'marked';
import { createHighlighterCore, type HighlighterCore } from 'shiki/core';
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript';
import { bundledLanguages, bundledLanguagesAlias } from 'shiki/langs';
import { mathBlock, mathInline } from './math.js';
import { neondeckTheme } from './theme.js';

export interface RenderOptions {
	/** Render $…$ and $$…$$. Default true. */
	math?: boolean;
	/** Highlight fenced code. Default true. */
	highlight?: boolean;
	/** One paragraph's worth: no <p> wrapper. Default false. */
	inline?: boolean;
	/** Give headings ids and # anchors. Default false. */
	anchors?: boolean;
	/** More marked extensions, such as citations. */
	extensions?: MarkedExtension[];
}

let hl: Promise<HighlighterCore> | undefined;
const highlighter = () => (hl ??= createHighlighterCore({ themes: [neondeckTheme], langs: [], engine: createJavaScriptRegexEngine() }));

type LangId = keyof typeof bundledLanguages;
const langId = (lang: string): LangId | undefined => {
	const l = lang.toLowerCase().trim().split(/\s/)[0];
	if (l in bundledLanguages) return l as LangId;
	if (l in bundledLanguagesAlias) return l as LangId;
	return undefined;
};

async function loadLangs(h: HighlighterCore, tokens: Token[]) {
	const want = new Set<LangId>();
	const walk = (ts: Token[]) => {
		for (const t of ts) {
			if (t.type === 'code' && t.lang) {
				const id = langId(t.lang);
				if (id) want.add(id);
			}
			const kids = (t as { tokens?: Token[]; items?: Token[] }).tokens ?? (t as { items?: Token[] }).items;
			if (kids) walk(kids);
		}
	};
	walk(tokens);
	const loaded = new Set(h.getLoadedLanguages());
	const missing = [...want].filter((l) => !loaded.has(l));
	const all = { ...bundledLanguages, ...bundledLanguagesAlias } as Record<string, (typeof bundledLanguages)[LangId]>;
	await Promise.all(missing.map((l) => h.loadLanguage(all[l]).catch(() => undefined)));
}

const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');

/** Only these link targets survive. Everything else becomes plain text. */
export function safeUrl(href: string): string | null {
	const h = href.trim();
	if (/^(https?:|mailto:)/i.test(h)) return h;
	if (/^[a-z][a-z0-9+.-]*:/i.test(h)) return null; // javascript:, data:, file:, vbscript: …
	return h; // relative paths and #fragments
}

// Heading text arrives as HTML: strip tags and entities before slugging. Keeps CJK.
const slugify = (s: string) =>
	s.toLowerCase().replace(/<[^>]+>/g, '').replace(/&#?\w+;/g, '').replace(/[^\w一-鿿]+/g, '-').replace(/^-|-$/g, '');

let purify: ReturnType<typeof DOMPurify> | null | undefined;
function sanitizer() {
	if (purify === undefined) {
		purify = typeof window !== 'undefined' ? DOMPurify(window) : null;
		purify?.addHook('afterSanitizeAttributes', (node) => {
			if (node.tagName === 'A' && node.getAttribute('href')?.match(/^https?:/i)) node.setAttribute('rel', 'noopener noreferrer');
		});
	}
	return purify;
}

export async function renderMarkdown(source: string, opts: RenderOptions = {}): Promise<string> {
	const { math = true, highlight = true, inline = false, anchors = false, extensions = [] } = opts;
	const h = highlight ? await highlighter() : null;
	const md = new Marked({ gfm: true });
	if (math) md.use({ extensions: [mathBlock, mathInline] });
	md.use({
		renderer: {
			html: ({ text }) => escape(text),
			link({ href, title, tokens }) {
				const inner = this.parser.parseInline(tokens);
				const url = safeUrl(href);
				if (url === null) return inner;
				return `<a href="${escape(url)}"${title ? ` title="${escape(title)}"` : ''}>${inner}</a>`;
			},
			image({ href, title, text }) {
				const url = safeUrl(href);
				if (url === null || /^mailto:/i.test(url)) return escape(text);
				return `<img src="${escape(url)}" alt="${escape(text)}"${title ? ` title="${escape(title)}"` : ''}>`;
			},
			code({ text, lang }) {
				const id = lang ? langId(lang) : undefined;
				if (!h) return `<pre><code>${escape(text)}</code></pre>\n`;
				const loaded = id && h.getLoadedLanguages().includes(id);
				return h.codeToHtml(text, { lang: loaded ? id : 'text', theme: 'neondeck' }) + '\n';
			},
			heading({ tokens, depth }) {
				const inner = this.parser.parseInline(tokens);
				if (!anchors) return `<h${depth}>${inner}</h${depth}>\n`;
				const id = slugify(inner);
				return `<h${depth} id="${id}"><a class="anchor" href="#${id}" aria-hidden="true" tabindex="-1">#</a>${inner}</h${depth}>\n`;
			}
		}
	});
	for (const e of extensions) md.use(e);

	let html: string;
	if (inline) {
		html = await md.parseInline(source);
	} else {
		const tokens = md.lexer(source);
		if (h) await loadLangs(h, tokens);
		html = md.parser(tokens);
	}
	const p = sanitizer();
	return p ? p.sanitize(html, { USE_PROFILES: { html: true, mathMl: true }, ADD_ATTR: ['aria-hidden', 'tabindex'] }) : html;
}
