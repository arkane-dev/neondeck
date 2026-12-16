// @vitest-environment jsdom
import { describe, expect, it } from 'vitest';
import { renderMarkdown, safeUrl } from './render.js';

const r = (s: string, o = {}) => renderMarkdown(s, o);

describe('maths', () => {
	it('renders inline and display maths with MathML for screen readers', async () => {
		const h = await r('Loss is $\\mathcal{L}_{t} = x^2$.\n\n$$\\sum_{i=1}^n a_i$$\n');
		expect(h).toContain('class="katex"');
		expect(h).toContain('<math');
		expect(h).toContain('class="math-display"');
		expect(h).not.toContain('$');
	});
	it('keeps underscores and asterisks inside maths', async () => {
		const h = await r('$a_1 * b_2 * c$');
		expect(h).not.toContain('<em>');
	});
	it('leaves dollars in code alone', async () => {
		const h = await r('Run `echo $HOME$` then:\n\n```bash\necho "$a and $b"\n```\n');
		expect(h).not.toContain('katex');
		expect(h).toContain('$HOME$');
	});
	it('leaves prices alone', async () => {
		expect(await r('It took $5 and $10 of credits.')).not.toContain('katex');
	});
	it('keeps an escaped dollar', async () => {
		expect(await r('Costs \\$5.')).not.toContain('katex');
	});
});

describe('code', () => {
	it('highlights a known language, loaded on demand', async () => {
		const h = await r('```python\ndef f(x):\n    return x\n```\n');
		expect(h).toContain('class="shiki neondeck"');
		expect(h).toMatch(/color:#ff2bd6[^>]*>def</i);
	});
	it('uses aliases and falls back to plain text', async () => {
		expect(await r('```py\nx = 1\n```\n')).toContain('shiki');
		const h = await r('```nosuchlang\n<b>x</b>\n```\n');
		expect(h).toContain('shiki');
		expect(h).toContain('&lt;b&gt;');
	});
	it('can skip highlighting', async () => {
		expect(await r('```python\nx\n```\n', { highlight: false })).toContain('<pre><code>x');
	});
});

describe('safety', () => {
	it('shows raw HTML as text', async () => {
		const h = await r('Hi <script>alert(1)</script> <img src=x onerror=alert(1)>\n\n<div onclick="x()">block</div>');
		expect(h).not.toMatch(/<script|<img|<div onclick/);
		expect(h).toContain('&lt;script&gt;');
	});
	it('drops dangerous link and image targets', async () => {
		const h = await r('[a](javascript:alert(1)) [b](data:text/html,x) ![c](javascript:x) [ok](https://example.org) [rel](./x.md) [frag](#top)');
		expect(h).not.toMatch(/javascript:|data:text/);
		expect(h).toContain('href="https://example.org"');
		expect(h).toContain('rel="noopener noreferrer"');
		expect(h).toContain('href="./x.md"');
		expect(h).toContain('href="#top"');
	});
	it('does not let maths inject HTML', async () => {
		const h = await r('$\\href{javascript:alert(1)}{x}$ and $\\htmlId{x}{y}$');
		// KaTeX refuses untrusted commands and shows their source as red text. No link, no id.
		expect(h).not.toMatch(/href=|<a\b|id="x"/);
		expect(h).toContain('color:#cc0000');
	});
	it('checks URLs', () => {
		expect(safeUrl(' JavaScript:alert(1)')).toBeNull();
		expect(safeUrl('vbscript:x')).toBeNull();
		expect(safeUrl('HTTPS://x.org')).toBe('HTTPS://x.org');
	});
});

describe('shape', () => {
	it('inline has no paragraph', async () => {
		expect(await r('*a* and $x$', { inline: true })).not.toContain('<p>');
	});
	it('anchors headings when asked, CJK included', async () => {
		expect(await r('## Results 结果', { anchors: true })).toContain('id="results-结果"');
		expect(await r('## Results')).toBe('<h2>Results</h2>\n');
	});
	it('renders GFM tables', async () => {
		expect(await r('| a | b |\n|---|---|\n| 1 | 2 |\n')).toContain('<table>');
	});
});
