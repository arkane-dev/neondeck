// Code blocks inside Markdown: ```python and the like get their own highlighting.
import { LanguageDescription } from '@codemirror/language';

export const languages = [
	LanguageDescription.of({ name: 'Python', alias: ['py', 'python3'], load: async () => (await import('@codemirror/lang-python')).python() }),
	LanguageDescription.of({ name: 'JSON', alias: ['json'], load: async () => (await import('@codemirror/lang-json')).json() }),
	LanguageDescription.of({ name: 'YAML', alias: ['yaml', 'yml'], load: async () => (await import('@codemirror/lang-yaml')).yaml() }),
	LanguageDescription.of({
		name: 'JavaScript', alias: ['js', 'javascript', 'ts', 'typescript'],
		load: async () => (await import('@codemirror/lang-javascript')).javascript({ typescript: true })
	}),
	LanguageDescription.of({ name: 'Go', alias: ['go'], load: async () => (await import('@codemirror/lang-go')).go() }),
	LanguageDescription.of({
		name: 'Shell', alias: ['sh', 'bash', 'shell', 'console'],
		load: async () => {
			const [{ StreamLanguage, LanguageSupport }, { shell }] = await Promise.all([
				import('@codemirror/language'), import('@codemirror/legacy-modes/mode/shell')
			]);
			return new LanguageSupport(StreamLanguage.define(shell));
		}
	})
];
