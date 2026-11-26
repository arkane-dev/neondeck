<!--
  AppShell: the frame every app and site lives in.
  ┌ brand │ nav + nav + nav            │ clock │ actions ┐  top bar (sticky)
  │ rail  │ main content (12-col grid inside)           │
  └ status bar: mono key/values, left = state, right = build ┘
  The rail is a thin HUD edge (ruler + vertical caption). `sidebar` replaces it with real nav.
  On narrow screens the nav folds behind a Menu button and opens as a list under the top bar.
  `menuBelow` sets where: sm folds below 720px (the default), md below 960px, lg below 1100px.
  Pick the size at which the nav and the top-bar actions stop fitting on one line.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import SysClock from './SysClock.svelte';
	import Ruler from './Ruler.svelte';

	export interface NavItem {
		label: string;
		href: string;
		active?: boolean;
	}
	interface Props {
		brand: string; // "CYBR_"
		home?: string; // brand link target; "#/" for hash-routed (Wails) apps
		nav?: NavItem[];
		railCaption?: string; // rotated text in the rail
		clock?: boolean;
		scanlines?: boolean;
		menuBelow?: 'sm' | 'md' | 'lg';
		logo?: Snippet;
		actions?: Snippet;
		sidebar?: Snippet;
		status?: Snippet;
		children?: Snippet;
	}
	let {
		brand,
		home = '/',
		nav = [],
		railCaption,
		clock = true,
		scanlines = false,
		menuBelow = 'sm',
		logo,
		actions,
		sidebar,
		status,
		children
	}: Props = $props();

	// Narrow screens: the nav sits behind a Menu button. Escape closes it and returns focus.
	let menuOpen = $state(false);
	let toggle: HTMLButtonElement | undefined = $state();
	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape' && menuOpen) {
			menuOpen = false;
			toggle?.focus();
		}
	}
</script>

<svelte:window onkeydown={onKey} />

<div class="nd-shell fold-{menuBelow}" class:has-sidebar={!!sidebar} class:nd-scanlines={scanlines}>
	<header class="topbar">
		<a class="brand" href={home}>
			<span class="mark">{#if logo}{@render logo()}{:else}◢◤{/if}</span>
			<span class="name">{brand}</span>
		</a>
		<nav id="nd-primary-nav" aria-label="Primary" class:open={menuOpen}>
			{#each nav as item, i (item.href)}
				{#if i > 0}<span class="sep" aria-hidden="true">+</span>{/if}
				<a
					href={item.href}
					class:active={item.active}
					aria-current={item.active ? 'page' : undefined}
					onclick={() => (menuOpen = false)}>{item.label}</a
				>
			{/each}
		</nav>
		<div class="right">
			{#if clock}<div class="clock"><SysClock /></div>{/if}
			{@render actions?.()}
			{#if nav.length}
				<button
					bind:this={toggle}
					class="menu-toggle"
					type="button"
					aria-expanded={menuOpen}
					aria-controls="nd-primary-nav"
					onclick={() => (menuOpen = !menuOpen)}
				>
					<span class="bars" aria-hidden="true"></span>
					<span class="visually-hidden">Menu</span>
				</button>
			{/if}
		</div>
	</header>

	<aside class="rail" aria-label={sidebar ? 'Sidebar' : undefined} aria-hidden={sidebar ? undefined : 'true'}>
		{#if sidebar}
			{@render sidebar()}
		{:else}
			<Ruler orientation="vertical" step={6} major={6} />
			{#if railCaption}<span class="caption">{railCaption}</span>{/if}
		{/if}
	</aside>

	<main>
		{@render children?.()}
	</main>

	<footer class="statusbar">
		{#if status}{@render status()}{:else}<span>&gt; READY</span>{/if}
	</footer>
</div>

<style>
	.nd-shell {
		display: grid;
		grid-template-columns: var(--nd-rail-w) minmax(0, 1fr);
		grid-template-rows: var(--nd-topbar-h) 1fr var(--nd-statusbar-h);
		grid-template-areas: 'top top' 'rail main' 'status status';
		min-height: 100dvh;
	}
	.has-sidebar { grid-template-columns: var(--nd-sidebar-w) minmax(0, 1fr); }

	.topbar {
		grid-area: top;
		position: sticky;
		top: 0;
		z-index: var(--nd-z-sticky);
		display: flex;
		align-items: stretch;
		border-bottom: 1px solid var(--nd-line);
		background: color-mix(in srgb, var(--nd-bg) 88%, transparent);
		backdrop-filter: blur(8px);
	}
	.brand {
		display: flex;
		align-items: center;
		gap: var(--nd-space-2);
		margin: var(--nd-space-2);
		padding: 0 var(--nd-space-4);
		background: var(--nd-accent);
		color: var(--nd-text-on-neon);
		font-family: var(--nd-font-display);
		font-weight: 700;
		font-size: var(--nd-text-lg);
		letter-spacing: 0.06em;
		text-decoration: none;
		clip-path: polygon(0 0, calc(100% - 8px) 0, 100% 8px, 100% 100%, 0 100%);
	}
	.brand:hover { color: var(--nd-text-on-neon); text-shadow: none; }
	.mark { display: inline-flex; font-size: 0.8em; letter-spacing: -0.2em; }
	nav {
		display: flex;
		flex: 1;
		align-items: center;
		gap: var(--nd-space-4);
		padding: 0 var(--nd-space-6);
		overflow-x: auto;
	}
	nav a {
		position: relative;
		color: var(--nd-text-dim);
		font-family: var(--nd-font-ui);
		font-size: var(--nd-text-sm);
		font-weight: 600;
		letter-spacing: var(--nd-tracking-label);
		text-decoration: none;
		text-transform: uppercase;
		white-space: nowrap;
	}
	nav a:hover { color: var(--nd-text); text-shadow: none; }
	nav a.active { color: var(--nd-accent); }
	nav a.active::after {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		bottom: -0.6rem;
		height: 2px;
		background: var(--nd-accent);
		box-shadow: var(--nd-glow-accent);
	}
	.sep { color: var(--nd-accent); font-family: var(--nd-font-mono); font-size: var(--nd-text-xs); }
	.right { display: flex; align-items: center; gap: var(--nd-space-4); padding-right: var(--nd-space-4); }
	.clock { padding: 0 var(--nd-space-4); border-inline: 1px solid var(--nd-line); align-self: stretch; display: grid; align-items: center; }

	/* Menu button: hidden until the nav no longer fits. Three bars, drawn in CSS, become a cross when open. */
	.menu-toggle {
		display: none;
		place-items: center;
		width: 40px;
		height: 40px;
		padding: 0;
		color: var(--nd-text);
		background: transparent;
		border: 1px solid var(--nd-line-strong, var(--nd-line));
		cursor: pointer;
	}
	.menu-toggle:hover, .menu-toggle[aria-expanded='true'] { border-color: var(--nd-accent); color: var(--nd-accent); }
	.menu-toggle:focus-visible { outline: 2px solid var(--nd-accent); outline-offset: 2px; }
	.bars, .bars::before, .bars::after {
		display: block;
		width: 18px;
		height: 2px;
		background: currentColor;
		transition: transform 150ms ease, background 150ms ease;
	}
	.bars { position: relative; }
	.bars::before, .bars::after { content: ''; position: absolute; left: 0; }
	.bars::before { top: -6px; }
	.bars::after { top: 6px; }
	.menu-toggle[aria-expanded='true'] .bars { background: transparent; }
	.menu-toggle[aria-expanded='true'] .bars::before { transform: translateY(6px) rotate(45deg); }
	.menu-toggle[aria-expanded='true'] .bars::after { transform: translateY(-6px) rotate(-45deg); }
	.visually-hidden { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }

	.rail {
		grid-area: rail;
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--nd-space-6);
		padding: var(--nd-space-6) 0;
		border-right: 1px solid var(--nd-line);
	}
	.rail :global(.nd-ruler) { height: 40%; }
	.caption {
		writing-mode: vertical-rl;
		transform: rotate(180deg);
		font-family: var(--nd-font-mono);
		font-size: 0.625rem;
		letter-spacing: 0.2em;
		color: var(--nd-accent);
		text-transform: uppercase;
	}
	.has-sidebar .rail { align-items: stretch; padding: var(--nd-space-4); }

	main { grid-area: main; min-width: 0; }

	.statusbar {
		grid-area: status;
		position: sticky;
		bottom: 0;
		display: flex;
		align-items: center;
		gap: var(--nd-space-6);
		padding: 0 var(--nd-space-4);
		border-top: 1px solid var(--nd-line);
		background: var(--nd-void);
		font-family: var(--nd-font-mono);
		font-size: var(--nd-text-2xs);
		color: var(--nd-text-mute);
		text-transform: uppercase;
		white-space: nowrap;
		overflow: hidden;
	}

	/* The nav folds behind the Menu button and opens as a full-width list under the top bar.
	   Each fold size includes the smaller ones, so the rules repeat with a wider class list. */
	@media (max-width: 1100px) {
		:is(.fold-lg).nd-shell { grid-template-rows: auto 1fr var(--nd-statusbar-h); }
		:is(.fold-lg) .topbar { flex-wrap: wrap; min-height: var(--nd-topbar-h); }
		:is(.fold-lg) .right { margin-left: auto; }
		:is(.fold-lg) .menu-toggle { display: grid; }
		:is(.fold-lg) nav { display: none; order: 3; flex-basis: 100%; flex-direction: column; align-items: stretch; gap: 0; padding: var(--nd-space-2) 0; border-top: 1px solid var(--nd-line); }
		:is(.fold-lg) nav.open { display: flex; }
		:is(.fold-lg) nav .sep { display: none; }
		:is(.fold-lg) nav a { padding: var(--nd-space-3) var(--nd-space-6); border-left: 3px solid transparent; }
		:is(.fold-lg) nav a.active { border-left-color: var(--nd-accent); }
		:is(.fold-lg) nav a.active::after { display: none; }
	}
	@media (max-width: 960px) {
		:is(.fold-lg, .fold-md).nd-shell { grid-template-rows: auto 1fr var(--nd-statusbar-h); }
		:is(.fold-lg, .fold-md) .topbar { flex-wrap: wrap; min-height: var(--nd-topbar-h); }
		:is(.fold-lg, .fold-md) .right { margin-left: auto; }
		:is(.fold-lg, .fold-md) .menu-toggle { display: grid; }
		:is(.fold-lg, .fold-md) nav { display: none; order: 3; flex-basis: 100%; flex-direction: column; align-items: stretch; gap: 0; padding: var(--nd-space-2) 0; border-top: 1px solid var(--nd-line); }
		:is(.fold-lg, .fold-md) nav.open { display: flex; }
		:is(.fold-lg, .fold-md) nav .sep { display: none; }
		:is(.fold-lg, .fold-md) nav a { padding: var(--nd-space-3) var(--nd-space-6); border-left: 3px solid transparent; }
		:is(.fold-lg, .fold-md) nav a.active { border-left-color: var(--nd-accent); }
		:is(.fold-lg, .fold-md) nav a.active::after { display: none; }
	}
	@media (max-width: 720px) {
		:is(.fold-lg, .fold-md, .fold-sm).nd-shell { grid-template-rows: auto 1fr var(--nd-statusbar-h); }
		:is(.fold-lg, .fold-md, .fold-sm) .topbar { flex-wrap: wrap; min-height: var(--nd-topbar-h); }
		:is(.fold-lg, .fold-md, .fold-sm) .right { margin-left: auto; }
		:is(.fold-lg, .fold-md, .fold-sm) .menu-toggle { display: grid; }
		:is(.fold-lg, .fold-md, .fold-sm) nav { display: none; order: 3; flex-basis: 100%; flex-direction: column; align-items: stretch; gap: 0; padding: var(--nd-space-2) 0; border-top: 1px solid var(--nd-line); }
		:is(.fold-lg, .fold-md, .fold-sm) nav.open { display: flex; }
		:is(.fold-lg, .fold-md, .fold-sm) nav .sep { display: none; }
		:is(.fold-lg, .fold-md, .fold-sm) nav a { padding: var(--nd-space-3) var(--nd-space-6); border-left: 3px solid transparent; }
		:is(.fold-lg, .fold-md, .fold-sm) nav a.active { border-left-color: var(--nd-accent); }
		:is(.fold-lg, .fold-md, .fold-sm) nav a.active::after { display: none; }
	}

	@media (max-width: 720px) {
		.nd-shell, .has-sidebar {
			grid-template-columns: minmax(0, 1fr);
			grid-template-rows: auto 1fr var(--nd-statusbar-h);
			grid-template-areas: 'top' 'main' 'status';
		}
		.rail { display: none; }
		.clock { display: none; }
		.brand { min-height: calc(var(--nd-topbar-h) - var(--nd-space-4)); }
		.right { gap: var(--nd-space-2); padding-right: var(--nd-space-2); }
		nav a { padding-inline: var(--nd-space-4); }
	}

	@media (prefers-reduced-motion: reduce) {
		.bars, .bars::before, .bars::after { transition: none; }
	}
</style>
