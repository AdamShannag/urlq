<script lang="ts">
	import type { Schema } from '@adamshannag/urlq';
	import { newCond, newGroup, type EditGroup, type EditNode } from '@urlq-demo/shared';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import SplitIcon from '@lucide/svelte/icons/split';
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '#lib/components/ui/button/index.js';
	import { cn } from '#lib/utils.js';
	import FilterGroup from './FilterGroup.svelte';
	import FilterRow from './FilterRow.svelte';

	let {
		group,
		schema,
		root = false,
		onchange,
		onremove
	}: {
		group: EditGroup;
		schema: Schema;
		root?: boolean;
		onchange: (next: EditGroup, typing?: boolean) => void;
		onremove?: () => void;
	} = $props();

	const field = $derived(schema.fields[1] ?? schema.fields[0]!);
	const size = $derived(root ? 'sm' : 'xs');

	function setItem(index: number, item: EditNode | undefined, typing = false) {
		const items = group.items.slice();
		if (item) items[index] = item;
		else items.splice(index, 1);
		onchange({ ...group, items }, typing);
	}

	function add(item: EditNode) {
		onchange({ ...group, items: [...group.items, item] });
	}

	function flip() {
		onchange({ ...group, or: !group.or });
	}
</script>

<div class={cn('flex flex-col gap-1.5', !root && 'border-border border-l-2 pl-3')} data-slot="filter-group">
	{#if !root}
		<div class="text-muted-foreground flex h-7 items-center gap-1 text-xs">
			Match
			<button
				type="button"
				onclick={flip}
				class="text-foreground hover:bg-muted rounded px-1 font-medium underline decoration-dotted underline-offset-4"
			>
				{group.or ? 'any' : 'all'}
			</button>
			of these
			{#if onremove}
				<Button variant="ghost" size="icon-xs" class="text-faint ml-auto" onclick={onremove} aria-label="Remove group">
					<XIcon />
				</Button>
			{/if}
		</div>
	{/if}

	{#each group.items as item, i (item.id)}
		{#if i > 0}
			<button
				type="button"
				onclick={flip}
				title="Switch to {group.or ? 'and' : 'or'}"
				class="text-hue hover:bg-muted self-start rounded px-1.5 py-0.5 font-mono text-xs transition-colors"
			>
				{group.or ? 'or' : 'and'}
			</button>
		{/if}
		{#if item.kind === 'cond'}
			<FilterRow cond={item} {schema} onchange={(next, typing) => setItem(i, next, typing)} onremove={() => setItem(i, undefined)} />
		{:else}
			<FilterGroup group={item} {schema} onchange={(next, typing) => setItem(i, next, typing)} onremove={() => setItem(i, undefined)} />
		{/if}
	{/each}

	<div class={cn('flex gap-1', root && 'pt-1')}>
		<Button variant="ghost" {size} class="text-muted-foreground" onclick={() => add(newCond(field))}>
			<PlusIcon data-icon="inline-start" />
			Condition
		</Button>
		<Button variant="ghost" {size} class="text-muted-foreground" onclick={() => add(newGroup(!group.or, [newCond(field)]))}>
			<SplitIcon data-icon="inline-start" />
			{group.or ? 'And group' : 'Or group'}
		</Button>
	</div>
</div>
