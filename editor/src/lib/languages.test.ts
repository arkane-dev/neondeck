import { describe, expect, it } from 'vitest';
import { languageFor, language, languageIds } from './languages';

describe('languageFor', () => {
	it.each([
		['train.py', 'python'], ['paper/main.tex', 'latex'], ['refs.bib', 'latex'], ['README.md', 'markdown'],
		['notes.qmd', 'markdown'], ['params.yaml', 'yaml'], ['dvc.yaml', 'yaml'], ['pyproject.toml', 'toml'],
		['uv.lock', 'toml'], ['metrics.json', 'json'], ['run.sh', 'shell'], ['job.slurm', 'shell'], ['Dockerfile', 'dockerfile'],
		['Makefile', 'shell'], ['kernel.cu', 'cpp'], ['main.go', 'go'], ['App.svelte', 'html'], ['x.ts', 'typescript'],
		['.gitignore', 'ini'], ['data.csv', 'text'], ['LICENSE', 'text'], ['C:\\work\\SIM.PY', 'python']
	])('%s → %s', (name, id) => {
		expect(languageFor(name).id).toBe(id);
	});
});

describe('every language loads', () => {
	for (const id of languageIds) {
		it(id, async () => {
			const ext = await language(id).load();
			expect(ext).toBeDefined();
		});
	}
});
