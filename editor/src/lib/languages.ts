// Which CodeMirror language a file gets, by its name. Languages load on demand, so an app pays
// for Python only when it opens a .py file.
import type { Extension } from '@codemirror/state';

export interface Language {
	id: string;
	label: string;
	load: () => Promise<Extension>;
}

const legacy = async (name: string): Promise<Extension> => {
	const { StreamLanguage } = await import('@codemirror/language');
	const modes: Record<string, () => Promise<Record<string, unknown>>> = {
		stex: () => import('@codemirror/legacy-modes/mode/stex'),
		toml: () => import('@codemirror/legacy-modes/mode/toml'),
		shell: () => import('@codemirror/legacy-modes/mode/shell'),
		r: () => import('@codemirror/legacy-modes/mode/r'),
		julia: () => import('@codemirror/legacy-modes/mode/julia'),
		clike: () => import('@codemirror/legacy-modes/mode/clike'),
		dockerfile: () => import('@codemirror/legacy-modes/mode/dockerfile'),
		properties: () => import('@codemirror/legacy-modes/mode/properties'),
		sql: () => import('@codemirror/legacy-modes/mode/sql')
	};
	const key: Record<string, [string, string]> = {
		latex: ['stex', 'stex'], toml: ['toml', 'toml'], shell: ['shell', 'shell'], r: ['r', 'r'], julia: ['julia', 'julia'],
		c: ['clike', 'c'], cpp: ['clike', 'cpp'], dockerfile: ['dockerfile', 'dockerFile'], ini: ['properties', 'properties'],
		sql: ['sql', 'standardSQL']
	};
	const [file, exp] = key[name];
	const mod = await modes[file]();
	return StreamLanguage.define(mod[exp] as Parameters<typeof StreamLanguage.define>[0]);
};

const LANGUAGES: Record<string, Language> = {
	python: { id: 'python', label: 'Python', load: async () => (await import('@codemirror/lang-python')).python() },
	markdown: {
		id: 'markdown', label: 'Markdown',
		load: async () => {
			const [{ markdown }, { languages }] = await Promise.all([import('@codemirror/lang-markdown'), import('./fenced.js')]);
			return markdown({ codeLanguages: languages });
		}
	},
	latex: { id: 'latex', label: 'LaTeX', load: () => legacy('latex') },
	json: { id: 'json', label: 'JSON', load: async () => (await import('@codemirror/lang-json')).json() },
	yaml: { id: 'yaml', label: 'YAML', load: async () => (await import('@codemirror/lang-yaml')).yaml() },
	toml: { id: 'toml', label: 'TOML', load: () => legacy('toml') },
	javascript: { id: 'javascript', label: 'JavaScript', load: async () => (await import('@codemirror/lang-javascript')).javascript({ jsx: true }) },
	typescript: { id: 'typescript', label: 'TypeScript', load: async () => (await import('@codemirror/lang-javascript')).javascript({ typescript: true, jsx: true }) },
	css: { id: 'css', label: 'CSS', load: async () => (await import('@codemirror/lang-css')).css() },
	html: { id: 'html', label: 'HTML', load: async () => (await import('@codemirror/lang-html')).html() },
	go: { id: 'go', label: 'Go', load: async () => (await import('@codemirror/lang-go')).go() },
	shell: { id: 'shell', label: 'Shell', load: () => legacy('shell') },
	r: { id: 'r', label: 'R', load: () => legacy('r') },
	julia: { id: 'julia', label: 'Julia', load: () => legacy('julia') },
	c: { id: 'c', label: 'C', load: () => legacy('c') },
	cpp: { id: 'cpp', label: 'C++', load: () => legacy('cpp') },
	dockerfile: { id: 'dockerfile', label: 'Dockerfile', load: () => legacy('dockerfile') },
	ini: { id: 'ini', label: 'INI', load: () => legacy('ini') },
	sql: { id: 'sql', label: 'SQL', load: () => legacy('sql') },
	text: { id: 'text', label: 'Plain text', load: async () => [] }
};

const BY_EXT: Record<string, string> = {
	py: 'python', pyi: 'python', pyw: 'python',
	md: 'markdown', markdown: 'markdown', qmd: 'markdown', rmd: 'markdown',
	tex: 'latex', sty: 'latex', cls: 'latex', bib: 'latex', bbl: 'latex',
	json: 'json', ipynb: 'json', geojson: 'json', jsonl: 'json',
	yaml: 'yaml', yml: 'yaml', cff: 'yaml',
	toml: 'toml',
	js: 'javascript', mjs: 'javascript', cjs: 'javascript', jsx: 'javascript',
	ts: 'typescript', mts: 'typescript', cts: 'typescript', tsx: 'typescript',
	css: 'css', html: 'html', htm: 'html', svelte: 'html', vue: 'html', xml: 'html', svg: 'html',
	go: 'go',
	sh: 'shell', bash: 'shell', zsh: 'shell', slurm: 'shell', sbatch: 'shell',
	r: 'r', jl: 'julia',
	c: 'c', h: 'c', cc: 'cpp', cpp: 'cpp', cxx: 'cpp', hpp: 'cpp', cu: 'cpp', cuh: 'cpp',
	ini: 'ini', cfg: 'ini', conf: 'ini', env: 'ini',
	sql: 'sql'
};

const BY_NAME: Record<string, string> = {
	dockerfile: 'dockerfile', containerfile: 'dockerfile', makefile: 'shell', '.bashrc': 'shell', '.zshrc': 'shell',
	'.env': 'ini', '.gitignore': 'ini', '.dvcignore': 'ini', 'uv.lock': 'toml', 'cargo.lock': 'toml'
};

/** The language for a file name or path. Unknown files are plain text. */
export function languageFor(name: string): Language {
	const base = (name.split(/[/\\]/).pop() ?? '').toLowerCase();
	const id = BY_NAME[base] ?? BY_EXT[base.includes('.') ? base.split('.').pop()! : ''] ?? 'text';
	return LANGUAGES[id];
}

/** A language by its id (python, latex, …). Unknown ids are plain text. */
export function language(id: string): Language {
	return LANGUAGES[id] ?? LANGUAGES.text;
}

export const languageIds = Object.keys(LANGUAGES);
