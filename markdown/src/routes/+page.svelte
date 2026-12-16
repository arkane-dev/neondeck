<!-- Demo: `npm run dev`, then open the page to see every kind of block. -->
<script lang="ts">
	import { Markdown } from '#lib';

	const sample = `## Results 结果

The loss is $\\mathcal{L} = -\\sum_i y_i \\log \\hat{y}_i$ and it fell by **12%**.

$$
\\operatorname{MSE} = \\frac{1}{n}\\sum_{i=1}^{n}(y_i - \\hat{y}_i)^2
$$

\`\`\`python
def step(model, batch):
    loss = model(batch).loss  # one step
    return loss.item()
\`\`\`

| Run | Seed | MSE |
|---|---|---|
| a | 1 | 0.031 |

> A quote, with \`code\` and a [link](https://example.org).

<script>alert('shown as text')<\/script>
`;
</script>

<svelte:head><title>Markdown demo</title></svelte:head>
<main style="max-width: 70ch; margin: 2rem auto; font-family: system-ui; color: #ecebff; background: #0b0c1d; padding: 2rem">
	<h1>Markdown demo</h1>
	<Markdown source={sample} />
</main>
