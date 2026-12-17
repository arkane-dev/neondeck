<!-- Demo: `npm run dev`, then open the page and edit. -->
<script lang="ts">
	import { Editor, languageIds } from '#lib';

	const samples: Record<string, string> = {
		'train.py': `import mlflow  # tracked runs\n\n\ndef step(model, batch, lr: float = 3e-4) -> float:\n    """One training step."""\n    loss = model(batch).loss\n    loss.backward()\n    return loss.item()\n\n\nclass Agent:\n    trust = {"human": 0.4, "agent": -0.84}\n`,
		'main.tex': `\\documentclass{article}\n\\usepackage{amsmath}\n\\begin{document}\n\\section{Results}\nThe loss fell by 12\\% \\cite{xie2024large}.\n\\begin{equation}\n  \\mathcal{L} = -\\sum_i y_i \\log \\hat{y}_i\n\\end{equation}\n\\end{document}\n`,
		'README.md': '# Agents\n\nRun it:\n\n```bash\nuv run python train.py --seed 1\n```\n\n- **Trust** game, *repeated*\n- [paper](https://arxiv.org/abs/2402.04559)\n',
		'params.yaml': 'train:\n  lr: 0.0003\n  seed: 1\n  agents: [gpt-4, llama2-13b]\n'
	};
	let file = $state('train.py');
	let value = $state(samples['train.py']);
	let saved = $state('');
</script>

<svelte:head><title>Editor demo</title></svelte:head>
<main style="max-width: 90ch; margin: 2rem auto; font-family: system-ui; color: #ecebff; background: #0b0c1d; padding: 2rem">
	<p>
		{#each Object.keys(samples) as f (f)}
			<button onclick={() => { file = f; value = samples[f]; }} aria-pressed={file === f}>{f}</button>
		{/each}
	</p>
	<div style="height: 22rem"><Editor bind:value filename={file} label={file} onsave={(v) => (saved = `saved ${v.length} chars`)} /></div>
	<p>{saved} · languages: {languageIds.join(', ')}</p>
</main>
