<script lang="ts">
	import './layout.css';
	import { ModeWatcher } from 'mode-watcher';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<title>urlq playground · Svelte</title>
</svelte:head>

<ModeWatcher />
<Tooltip.Provider delayDuration={300}>
	{@render children()}
</Tooltip.Provider>
