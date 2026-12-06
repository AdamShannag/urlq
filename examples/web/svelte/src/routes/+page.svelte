<script lang="ts">
	import { formatCount, inBrowser } from '@urlq-demo/shared';
	import ServerOffIcon from '@lucide/svelte/icons/server-off';
	import FilterBuilder from '#lib/filter/FilterBuilder.svelte';
	import MobileBar from '#lib/MobileBar.svelte';
	import QueryEditor from '#lib/QueryEditor.svelte';
	import Sidebar from '#lib/Sidebar.svelte';
	import Workspace from '#lib/Workspace.svelte';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { Playground } from '#lib/playground.svelte.js';

	const pg = new Playground();
</script>

<div class="bg-ground flex min-h-svh">
	<Sidebar {pg} />
	<div class="flex min-w-0 flex-1 flex-col lg:py-2 lg:pr-2">
		<MobileBar {pg} />
		<main class="bg-background flex min-w-0 flex-1 flex-col lg:rounded-2xl lg:border">
			<header class="flex flex-col gap-4 border-b px-4 pt-5 pb-5 sm:px-6">
				<div class="flex flex-col gap-1">
					<h1 class="text-[22px] leading-7 font-semibold tracking-tight">Posts</h1>
					{#if !pg.result && inBrowser && !pg.error}
						<p class="text-muted-foreground text-[13px]">Starting Postgres in your browser…</p>
					{:else if !pg.result}
						<Skeleton class="h-4 w-72" />
					{:else if pg.error}
						<p class="text-muted-foreground text-[13px]">Showing the last query that ran until this one is fixed.</p>
					{:else}
						<p class="text-muted-foreground text-[13px] tabular-nums">
							<span class="text-foreground"
								>{pg.urlq.query.cursor ? `${formatCount(pg.result.total)} posts from the cursor on` : pg.urlq.query.filter ? `${formatCount(pg.result.total)} posts match` : `All ${formatCount(pg.result.total)} posts`}</span
							>
							· page and count in {pg.result.ms} ms through <span class="text-foreground font-mono">{pg.result.adapter}</span>
						</p>
					{/if}
				</div>
				{#if pg.schema}
					<QueryEditor {pg} schema={pg.schema} />
				{:else}
					<Skeleton class="h-11 w-full" />
				{/if}
			</header>

			{#if pg.schema}
				<div class="grid flex-1 lg:grid-cols-[minmax(0,22rem)_minmax(0,1fr)]">
					<aside class="border-b px-4 py-5 sm:px-6 lg:border-r lg:border-b-0">
						<div class="lg:sticky lg:top-5">
							<FilterBuilder {pg} schema={pg.schema} />
						</div>
					</aside>
					<Workspace {pg} schema={pg.schema} />
				</div>
			{:else if pg.error}
				<Empty.Root class="flex-1">
					<Empty.Header>
						<Empty.Media variant="icon"><ServerOffIcon /></Empty.Media>
						<Empty.Title>{inBrowser ? "The playground couldn't start" : "The API isn't answering"}</Empty.Title>
						<Empty.Description>
							{#if inBrowser}
								It runs Go as WebAssembly and Postgres in your browser, which needs a recent browser. ({pg.error.message})
							{:else}
								Run <code class="font-mono">docker compose up</code> in <code class="font-mono">examples/</code>, or start the Go
								server on port 8080. ({pg.error.message})
							{/if}
						</Empty.Description>
					</Empty.Header>
				</Empty.Root>
			{:else}
				<div class="grid flex-1 gap-6 p-6 lg:grid-cols-[22rem_1fr]">
					<Skeleton class="h-64" />
					<Skeleton class="h-96" />
				</div>
			{/if}
		</main>
	</div>
</div>
