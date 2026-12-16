<!-- Rendered Markdown with maths and code. External links go to `onlink` when given (a desktop
     app opens them in the browser), otherwise they open as normal links. -->
<script lang="ts">
	import 'katex/dist/katex.min.css';
	import './markdown.css';
	import { renderMarkdown, type RenderOptions } from './render.js';

	let {
		source,
		options = {},
		onlink,
		class: cls = ''
	}: { source: string; options?: RenderOptions; onlink?: (url: string) => void; class?: string } = $props();

	let html = $state('');
	let seq = 0;
	$effect(() => {
		const n = ++seq;
		const src = source;
		const opts = { ...options };
		renderMarkdown(src, opts).then((out) => {
			if (n === seq) html = out; // a newer source arrived while this one rendered
		});
	});

	function click(e: MouseEvent) {
		const a = (e.target as HTMLElement).closest('a');
		const href = a?.getAttribute('href') ?? '';
		if (onlink && /^(https?:|mailto:)/i.test(href)) {
			e.preventDefault();
			onlink(href);
		}
	}
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions: clicks come from the links inside, which have their own keys -->
<svelte:element this={options.inline ? 'span' : 'div'} class="nd-md {cls}" class:inline={options.inline} onclick={click}>
	{@html html}
</svelte:element>
