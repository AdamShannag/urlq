<script lang="ts">
	import { isGroup, takesValue, type Filter, type Value } from '@adamshannag/urlq';
	import { opLabels } from '@urlq-demo/shared';
	import ParsedNode from './ParsedNode.svelte';

	let { f }: { f: Filter } = $props();

	function literal(v: Value) {
		if (v instanceof Date) return { text: v.toISOString().replace(/\.000Z$/, 'Z'), kind: 'number' };
		if (typeof v === 'string') return { text: `"${v}"`, kind: 'string' };
		return { text: String(v), kind: 'number' };
	}
</script>

{#if isGroup(f)}
	<div class="flex flex-col gap-1.5">
		<span class="text-muted-foreground text-xs">{f.or ? 'any of' : 'all of'}</span>
		<div class="border-border flex flex-col gap-1.5 border-l-2 pl-3">
			{#each f.nodes as n, i (i)}
				<ParsedNode f={n} />
			{/each}
		</div>
	</div>
{:else}
	{@const op = f.op ?? 'eq'}
	<div class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 font-mono text-[13px]">
		<span class="font-medium">{f.field}</span>
		<span class="text-muted-foreground font-sans">{opLabels[op]}</span>
		{#if takesValue(op)}
			<span
				>{#each f.values as v, i (i)}{@const l = literal(v)}{#if i > 0}<span class="text-faint">, </span>{/if}<span class="tok-{l.kind}"
						>{l.text}</span
					>{/each}</span
			>
		{/if}
	</div>
{/if}
