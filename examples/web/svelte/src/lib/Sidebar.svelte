<script lang="ts">
	import { parse } from '@adamshannag/urlq';
	import { adapterPackages, adapters, repository, savedViews } from '@urlq-demo/shared';
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import SunIcon from '@lucide/svelte/icons/sun';
	import { mode, toggleMode } from 'mode-watcher';
	import Mark from '#lib/Mark.svelte';
	import NavItem from '#lib/NavItem.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { Playground } from '#lib/playground.svelte.js';

	let { pg }: { pg: Playground } = $props();

	const reactUrl = import.meta.env.VITE_REACT_URL ?? '../react/';
	const views = $derived(savedViews(pg.schema));
	const active = $derived(views.find((v) => v.search === pg.urlq.search));
	const link =
		'text-muted-foreground hover:bg-active/60 hover:text-foreground flex items-center justify-between rounded-md px-2 py-1.5 text-[13px] transition-colors';
</script>

<aside class="sticky top-0 hidden h-svh w-[228px] shrink-0 flex-col gap-6 overflow-y-auto px-2 py-4 lg:flex">
	<div class="flex items-center gap-2.5 px-3">
		<Mark class="size-6" />
		<div class="flex flex-col">
			<span class="text-sm leading-4 font-semibold">urlq</span>
			<span class="text-faint text-xs leading-4">Playground</span>
		</div>
	</div>

	<section class="flex flex-col gap-1">
		<h2 class="text-faint px-3 pb-1 text-xs">Views</h2>
		{#each views as v (v.name)}
			<NavItem
				active={active === v}
				onclick={() => pg.urlq.set(pg.schema ? parse(v.search, pg.schema) : {})}
				title={v.name}
				sub={v.about}
			/>
		{/each}
	</section>

	<section class="flex flex-col gap-1">
		<h2 class="text-faint px-3 pb-1 text-xs">SQL builder</h2>
		{#each adapters as a (a)}
			<NavItem active={pg.adapter === a} onclick={() => (pg.adapter = a)} title={a} sub={adapterPackages[a]} mono />
		{/each}
	</section>

	<div class="mt-auto flex flex-col gap-1 px-1">
		<a href={reactUrl} class={link}>Same app in React <ExternalLinkIcon class="size-3.5" /></a>
		<a href={repository} class={link}>Source on GitHub <ExternalLinkIcon class="size-3.5" /></a>
		<Button variant="ghost" size="sm" class="text-muted-foreground justify-between px-2 text-[13px] font-normal" onclick={toggleMode}>
			{mode.current === 'dark' ? 'Light theme' : 'Dark theme'}
			{#if mode.current === 'dark'}<SunIcon data-icon="inline-end" />{:else}<MoonIcon data-icon="inline-end" />{/if}
		</Button>
	</div>
</aside>
