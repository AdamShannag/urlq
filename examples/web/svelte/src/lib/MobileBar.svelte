<script lang="ts">
	import { parse } from '@adamshannag/urlq';
	import { adapters, savedViews, type Adapter } from '@urlq-demo/shared';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import SunIcon from '@lucide/svelte/icons/sun';
	import { mode, toggleMode } from 'mode-watcher';
	import Mark from '#lib/Mark.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import type { Playground } from '#lib/playground.svelte.js';

	let { pg }: { pg: Playground } = $props();

	const views = $derived(savedViews(pg.schema));
	const active = $derived(views.find((v) => v.search === pg.urlq.search));
</script>

<header class="flex h-12 items-center gap-2 px-4 lg:hidden">
	<Mark class="size-6" />
	<span class="text-sm font-semibold">urlq</span>
	<div class="ml-auto flex items-center gap-1">
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="sm">
						{active?.name ?? 'Custom query'}
						<ChevronDownIcon data-icon="inline-end" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-64">
				<DropdownMenu.Group>
					<DropdownMenu.Label>Views</DropdownMenu.Label>
					<DropdownMenu.RadioGroup
						value={active?.name ?? ''}
						onValueChange={(name) => {
							const v = views.find((x) => x.name === name);
							if (v && pg.schema) pg.urlq.set(parse(v.search, pg.schema));
						}}
					>
						{#each views as v (v.name)}
							<DropdownMenu.RadioItem value={v.name}>{v.name}</DropdownMenu.RadioItem>
						{/each}
					</DropdownMenu.RadioGroup>
				</DropdownMenu.Group>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="ghost" size="sm" class="font-mono">
						{pg.adapter}
						<ChevronDownIcon data-icon="inline-end" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end">
				<DropdownMenu.Group>
					<DropdownMenu.Label>SQL builder</DropdownMenu.Label>
					<DropdownMenu.RadioGroup value={pg.adapter} onValueChange={(a) => (pg.adapter = a as Adapter)}>
						{#each adapters as a (a)}
							<DropdownMenu.RadioItem value={a} class="font-mono">{a}</DropdownMenu.RadioItem>
						{/each}
					</DropdownMenu.RadioGroup>
				</DropdownMenu.Group>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<Button variant="ghost" size="icon-sm" onclick={toggleMode} aria-label="Toggle theme">
			{#if mode.current === 'dark'}<SunIcon />{:else}<MoonIcon />{/if}
		</Button>
	</div>
</header>
