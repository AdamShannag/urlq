<script lang="ts">
	import { highlight, pretty, type Statement } from '@urlq-demo/shared';
	import CopyButton from '#lib/CopyButton.svelte';

	let { title, about, statement }: { title: string; about: string; statement: Statement } = $props();

	const sql = $derived(pretty(statement.sql));

	function typeOf(v: unknown) {
		if (v === null) return 'null';
		if (typeof v === 'string' && /^\d{4}-\d\d-\d\dT/.test(v)) return 'time';
		return typeof v === 'number' ? (Number.isInteger(v) ? 'int' : 'float') : typeof v === 'boolean' ? 'bool' : 'text';
	}
</script>

<section class="flex flex-col gap-2">
	<div class="flex items-center gap-2">
		<h3 class="text-sm font-semibold">{title}</h3>
		<span class="text-faint text-[13px]">{about}</span>
		<span class="ml-auto"><CopyButton text={sql} label="Copy SQL" /></span>
	</div>
	<pre class="code whitespace-pre-wrap">{#each highlight(sql) as t, i (i)}<span class="tok-{t.kind}">{t.text}</span>{/each}</pre>
	{#if statement.args.length}
		<table class="w-full max-w-xl text-[13px]">
			<thead>
				<tr class="text-muted-foreground text-left text-xs">
					<th class="w-16 py-1.5 font-normal">Param</th>
					<th class="py-1.5 font-normal">Value</th>
					<th class="w-16 py-1.5 text-right font-normal">Type</th>
				</tr>
			</thead>
			<tbody class="font-mono">
				{#each statement.args as arg, i (i)}
					<tr class="border-rule border-t">
						<td class="tok-param py-1.5">${i + 1}</td>
						<td class="py-1.5 break-all">{typeof arg === 'string' ? arg : JSON.stringify(arg)}</td>
						<td class="text-faint py-1.5 text-right font-sans text-xs">{typeOf(arg)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}
</section>
