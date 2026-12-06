<script lang="ts">
	import { encode, type Schema } from '@adamshannag/urlq';
	import { countConds, fromEditor, toEditor, type EditGroup } from '@urlq-demo/shared';
	import { untrack } from 'svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { Playground } from '#lib/playground.svelte.js';
	import FilterGroup from './FilterGroup.svelte';

	let { pg, schema }: { pg: Playground; schema: Schema } = $props();

	let tree = $state.raw<EditGroup>(untrack(() => toEditor(pg.urlq.query.filter, schema)));
	let written = untrack(() => encode({ filter: pg.urlq.query.filter }, schema));

	$effect(() => {
		const filter = pg.urlq.query.filter;
		const search = encode({ filter }, schema);
		if (search !== written) {
			written = search;
			tree = toEditor(filter, schema);
		}
	});

	function commit(next: EditGroup, typing = false) {
		tree = next;
		const filter = fromEditor(next, schema);
		written = encode({ filter }, schema);
		pg.urlq.update({ filter }, { replace: typing });
	}

	const count = $derived(countConds(tree));
</script>

<section aria-labelledby="filter-heading" class="flex flex-col gap-3">
	<div class="flex h-8 items-center gap-2">
		<h2 id="filter-heading" class="text-sm font-semibold">Filter</h2>
		<span class="text-faint text-[13px] tabular-nums">{count ? `${count} condition${count === 1 ? '' : 's'}` : 'none'}</span>
		{#if count > 0}
			<Button variant="ghost" size="xs" class="text-muted-foreground ml-auto" onclick={() => commit({ ...tree, items: [] })}>Clear</Button>
		{/if}
	</div>
	{#if count === 0}
		<p class="text-muted-foreground text-[13px]">Every post is shown. Conditions you add here are written to the query string as you type.</p>
	{/if}
	<FilterGroup group={tree} {schema} root onchange={commit} />
</section>
