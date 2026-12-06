<script lang="ts">
	import type { Schema } from '@adamshannag/urlq';
	import { curl, curlNote, formatCount } from '@urlq-demo/shared';
	import CopyButton from '#lib/CopyButton.svelte';
	import ParsedNode from '#lib/ParsedNode.svelte';
	import Results from '#lib/Results.svelte';
	import SqlBlock from '#lib/SqlBlock.svelte';
	import { Spinner } from '#lib/components/ui/spinner/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import type { Playground } from '#lib/playground.svelte.js';

	let { pg, schema }: { pg: Playground; schema: Schema } = $props();

	let tab = $state('results');
	const tabClass =
		'flex-none px-0 after:bottom-[-1px] focus-visible:border-transparent focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none';
	const query = $derived(pg.urlq.query);
	const sort = $derived(query.sort?.map((s) => `${s.field} ${s.desc ? 'descending' : 'ascending'}`).join(', '));
	const command = $derived(curl(pg.adapter, pg.urlq.search, location.origin));
</script>

<Tabs.Root bind:value={tab} class="min-w-0 gap-0">
	<div class="flex h-12 items-end border-b px-4 sm:px-6">
		<Tabs.List variant="line" class="h-10 gap-4 p-0">
			<Tabs.Trigger value="results" class={tabClass}>
				Results
				{#if pg.loading}
					<Spinner class="text-faint size-3" />
				{:else if pg.result && !pg.urlq.query.cursor}
					<span class="text-faint text-xs font-normal tabular-nums">{formatCount(pg.result.total)}</span>
				{/if}
			</Tabs.Trigger>
			<Tabs.Trigger value="sql" class={tabClass}>SQL</Tabs.Trigger>
			<Tabs.Trigger value="parsed" class={tabClass}>Parsed</Tabs.Trigger>
			<Tabs.Trigger value="curl" class={tabClass}>curl</Tabs.Trigger>
		</Tabs.List>
	</div>

	<Tabs.Content value="results" class="min-w-0">
		<Results {pg} {schema} />
	</Tabs.Content>

	<Tabs.Content value="sql">
		{#if pg.result}
			<div class="flex flex-col gap-8 px-6 py-5">
				<SqlBlock title="Page" about="rows for this page, built by {pg.result.adapter}" statement={pg.result.page} />
				<SqlBlock title="Count" about="the total, run at the same time" statement={pg.result.count} />
			</div>
		{/if}
	</Tabs.Content>

	<Tabs.Content value="parsed">
		{#if pg.result}
			<div class="grid gap-8 px-6 py-5 xl:grid-cols-2">
				<section class="flex min-w-0 flex-col gap-2">
					<div class="flex h-6 items-center gap-2">
						<h3 class="text-sm font-semibold">Filter</h3>
						<span class="text-faint truncate text-[13px]">parsed in the browser, typed from the schema</span>
					</div>
					<div class="bg-raised rounded-lg p-4">
						{#if query.filter}
							<ParsedNode f={query.filter} />
						{:else}
							<p class="text-muted-foreground text-[13px]">No filter: every post.</p>
						{/if}
						<dl class="border-border mt-4 grid grid-cols-[5rem_1fr] gap-y-1 border-t pt-3 text-[13px]">
							<dt class="text-muted-foreground">Sort</dt>
							<dd class="font-mono">{#if sort}{sort}{:else}<span class="text-faint">server default</span>{/if}</dd>
							<dt class="text-muted-foreground">Fields</dt>
							<dd class="font-mono break-words">
								{#if query.fields}{query.fields.join(', ')}{:else}<span class="text-faint">server default</span>{/if}
							</dd>
							<dt class="text-muted-foreground">Page</dt>
							<dd class="font-mono tabular-nums">
								limit {#if query.limit}{query.limit}{:else}<span class="text-faint">default</span>{/if}, {#if query.cursor}after a cursor{:else}offset {query.offset ?? 0}{/if}
							</dd>
						</dl>
					</div>
				</section>
				<div class="flex min-w-0 flex-col gap-8">
					<section class="flex min-w-0 flex-col gap-2">
						<div class="flex h-6 items-center gap-2">
							<h3 class="text-sm font-semibold">Canonical</h3>
							<span class="text-faint truncate text-[13px]">Schema.Encode on the server, defaults filled in</span>
							<span class="ml-auto"><CopyButton text={pg.result.canonical} label="Copy" /></span>
						</div>
						<pre class="code break-all whitespace-pre-wrap">{pg.result.canonical || '(empty)'}</pre>
					</section>
					<section class="flex min-w-0 flex-col gap-2">
						<div class="flex h-6 items-center gap-2">
							<h3 class="text-sm font-semibold">Server tree</h3>
							<span class="text-faint truncate text-[13px]">the urlq.Node the Go code built</span>
						</div>
						<pre class="code max-h-80">{JSON.stringify(pg.result.filter, null, 2)}</pre>
					</section>
				</div>
			</div>
		{/if}
	</Tabs.Content>

	<Tabs.Content value="curl">
		<section class="flex flex-col gap-2 px-6 py-5">
			<div class="flex h-6 items-center gap-2">
				<h3 class="text-sm font-semibold">Call the API yourself</h3>
				<span class="text-faint truncate text-[13px]">{curlNote}</span>
				<span class="ml-auto"><CopyButton text={command} label="Copy" /></span>
			</div>
			<pre class="code break-all whitespace-pre-wrap">{command}</pre>
		</section>
	</Tabs.Content>
</Tabs.Root>
