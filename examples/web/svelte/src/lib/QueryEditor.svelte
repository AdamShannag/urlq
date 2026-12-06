<script lang="ts">
	import { parse, UrlqError, type Schema } from '@adamshannag/urlq';
	import { ApiError, lexQuery } from '@urlq-demo/shared';
	import CheckIcon from '@lucide/svelte/icons/check';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import CornerDownLeftIcon from '@lucide/svelte/icons/corner-down-left';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Kbd } from '#lib/components/ui/kbd/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import type { Playground } from '#lib/playground.svelte.js';
	import { cn } from '#lib/utils.js';

	let { pg, schema }: { pg: Playground; schema: Schema } = $props();

	let draft = $state<string>();
	let local = $state.raw<UrlqError>();
	let copied = $state(false);
	let input = $state<HTMLInputElement>();
	let mirror = $state<HTMLDivElement>();

	const value = $derived(draft ?? pg.urlq.search);
	const dirty = $derived(draft !== undefined && draft !== pg.urlq.search);

	const problem = $derived.by(() => {
		const err = local ?? (draft === undefined ? pg.error : undefined);
		if (err instanceof UrlqError) return { message: err.message, pos: err.pos, field: err.field, source: 'browser' };
		if (err instanceof ApiError && err.kind !== 'internal' && err.kind !== 'adapter') {
			return { message: `${err.kind}: ${err.message}`, pos: err.pos, field: err.field ?? '', source: 'server' };
		}
		return undefined;
	});

	const pieces = $derived.by(() => {
		const mark = problem?.pos;
		let at = 0;
		const out = lexQuery(value).map((t) => {
			const start = at;
			at += t.text.length;
			const k = mark !== undefined && mark >= start && mark < at ? mark - start : -1;
			return { kind: t.kind, before: k < 0 ? t.text : t.text.slice(0, k), marked: k < 0 ? '' : t.text[k]!, after: k < 0 ? '' : t.text.slice(k + 1) };
		});
		return { out, tail: mark !== undefined && mark >= value.length };
	});

	function sync() {
		requestAnimationFrame(() => {
			if (mirror && input) mirror.scrollLeft = input.scrollLeft;
		});
	}

	function reset() {
		draft = undefined;
		local = undefined;
	}

	function apply() {
		if (draft === undefined) return;
		try {
			pg.urlq.set(parse(draft, schema));
			reset();
		} catch (err) {
			if (err instanceof UrlqError) local = err;
			else throw err;
		}
	}

	async function copy() {
		await navigator.clipboard.writeText(location.href);
		copied = true;
		setTimeout(() => (copied = false), 1500);
	}
</script>

<div class="flex flex-col gap-2">
	<div
		class={cn(
			'border-input bg-background focus-within:border-ring focus-within:ring-ring/20 flex h-11 items-center rounded-lg border transition-[border-color,box-shadow] focus-within:ring-3',
			problem && 'border-destructive focus-within:border-destructive focus-within:ring-destructive/20'
		)}
	>
		<span class="text-faint hidden shrink-0 pr-1 pl-3.5 font-mono text-[13px] select-none sm:inline">
			GET /api/{pg.adapter}/posts?
		</span>
		<div class="relative h-full min-w-0 flex-1">
			<div
				bind:this={mirror}
				aria-hidden="true"
				class="pointer-events-none absolute inset-0 flex items-center overflow-hidden px-3 font-mono text-[13px] whitespace-pre sm:pl-0.5"
			>
				<span class="pr-3"
					>{#each pieces.out as p, i (i)}<span class="q-{p.kind}"
							>{p.before}{#if p.marked}<span class="decoration-destructive underline decoration-wavy decoration-2 underline-offset-4"
									>{p.marked}</span
								>{p.after}{/if}</span
						>{/each}{#if pieces.tail}<span class="decoration-destructive underline decoration-wavy decoration-2 underline-offset-4"
						>{' '}</span
					>{/if}</span
				>
			</div>
			<input
				bind:this={input}
				{value}
				spellcheck="false"
				autocomplete="off"
				aria-label="Query string"
				aria-invalid={!!problem}
				placeholder="title[icontains]=go&sort=-views"
				class="caret-foreground placeholder:text-faint absolute inset-0 w-full bg-transparent px-3 font-mono text-[13px] text-transparent outline-none sm:pl-0.5"
				oninput={(e) => {
					draft = e.currentTarget.value;
					local = undefined;
					sync();
				}}
				onscroll={sync}
				onselect={sync}
				onkeydown={(e) => {
					if (e.key === 'Enter') apply();
					if (e.key === 'Escape') reset();
				}}
				onblur={() => {
					if (draft === pg.urlq.search) draft = undefined;
				}}
			/>
		</div>
		<div class="flex shrink-0 items-center gap-1 pr-1.5">
			{#if dirty}
				<Button size="sm" onclick={apply}>Run <CornerDownLeftIcon data-icon="inline-end" /></Button>
			{:else}
				<Tooltip.Root>
					<Tooltip.Trigger>
						{#snippet child({ props })}
							<Button {...props} variant="ghost" size="icon-sm" onclick={copy} aria-label="Copy link to this query">
								{#if copied}<CheckIcon />{:else}<CopyIcon />{/if}
							</Button>
						{/snippet}
					</Tooltip.Trigger>
					<Tooltip.Content>Copy link to this query</Tooltip.Content>
				</Tooltip.Root>
			{/if}
		</div>
	</div>
	{#if problem}
		<p role="alert" class="text-destructive text-[13px]">
			Rejected by the {problem.source} at character {problem.pos + 1}{#if problem.field}{' '}on
				<span class="font-mono">{problem.field}</span>{/if}: {problem.message}
		</p>
	{:else if dirty}
		<p class="text-muted-foreground text-[13px]">Press <Kbd>Enter</Kbd> to run, <Kbd>Esc</Kbd> to discard.</p>
	{/if}
</div>
