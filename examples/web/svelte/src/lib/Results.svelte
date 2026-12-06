<script lang="ts">
	import type { Schema } from '@adamshannag/urlq';
	import { bindTable } from '@adamshannag/urlq-tanstack';
	import { columns, formatCell, formatCount } from '@urlq-demo/shared';
	import { untrack } from 'svelte';
	import {
		columnFilteringFeature,
		columnVisibilityFeature,
		createTable,
		rowPaginationFeature,
		rowSortingFeature,
		tableFeatures,
		type ColumnDef
	} from '@tanstack/svelte-table';
	import ArrowDownIcon from '@lucide/svelte/icons/arrow-down';
	import ArrowUpIcon from '@lucide/svelte/icons/arrow-up';
	import ChevronLeftIcon from '@lucide/svelte/icons/chevron-left';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import ChevronsLeftIcon from '@lucide/svelte/icons/chevrons-left';
	import ChevronsRightIcon from '@lucide/svelte/icons/chevrons-right';
	import Columns3Icon from '@lucide/svelte/icons/columns-3';
	import SearchXIcon from '@lucide/svelte/icons/search-x';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as Empty from '#lib/components/ui/empty/index.js';
	import * as Select from '#lib/components/ui/select/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import type { Playground } from '#lib/playground.svelte.js';
	import { cn } from '#lib/utils.js';

	type Row = Record<string, unknown>;

	let { pg, schema }: { pg: Playground; schema: Schema } = $props();

	const features = tableFeatures({
		rowSortingFeature,
		columnVisibilityFeature,
		columnFilteringFeature,
		rowPaginationFeature
	});

	const defs: ColumnDef<typeof features, Row>[] = columns.map((c) => ({
		id: c.field,
		header: c.label,
		accessorFn: (row: Row) => row[c.field],
		enableHiding: c.field !== 'id'
	}));

	const numeric = new Set(columns.filter((c) => c.align === 'end').map((c) => c.field));
	const statusPill: Record<string, string> = {
		published: 'bg-pill-positive text-pill-positive-ink',
		draft: 'bg-pill-warning text-pill-warning-ink',
		archived: 'bg-pill-neutral text-pill-neutral-ink'
	};

	const sortable = $derived(new Set(schema.fields.filter((f) => f.sortable).map((f) => f.name)));
	const bound = untrack(() => bindTable(pg.store, { columns: columns.map((c) => c.field), pageSize: schema.limit }));

	const table = createTable({
		features,
		columns: defs,
		get data() {
			return pg.result?.rows ?? [];
		},
		get rowCount() {
			return pg.result?.total ?? 0;
		},
		getRowId: (row) => String(row.id),
		enableMultiSort: true,
		isMultiSortEvent: (e) => (e as MouseEvent).shiftKey,
		...bound
	});

	const result = $derived(pg.result);
	const total = $derived(result?.total ?? 0);
	const pagination = $derived(bound.state.pagination);
	const first = $derived(Math.min(pagination.pageIndex * pagination.pageSize + 1, total));
	const last = $derived(Math.min((pagination.pageIndex + 1) * pagination.pageSize, total));
	const visible = $derived(table.getVisibleLeafColumns());
	const cursor = $derived(pg.urlq.query.cursor);
	const nextCursor = () => pg.store.update({ cursor: result?.next, offset: undefined });
	const dim = $derived((pg.loading && !!result) || !!pg.error);
	const cellBase = 'first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6';
</script>

<div class="flex min-w-0 flex-col">
	<div class="flex h-12 items-center justify-between gap-3 px-4 sm:px-6">
		<p class="text-muted-foreground text-[13px] tabular-nums">
			{#if !result}
				Loading posts…
			{:else if total && cursor}
				<span class="text-foreground">{formatCount(result.rows.length)}</span> posts on this keyset page
			{:else if total}
				<span class="text-foreground">{formatCount(first)}–{formatCount(last)}</span> of {formatCount(total)} posts
			{:else}
				No posts
			{/if}
		</p>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="outline" size="sm">
						<Columns3Icon data-icon="inline-start" />
						Columns
						<span class="text-faint tabular-nums">{visible.length}</span>
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-56">
				<DropdownMenu.Group>
					<DropdownMenu.Label class="text-muted-foreground font-normal">
						Sent to the server as <span class="text-foreground font-mono">fields=</span>
					</DropdownMenu.Label>
					{#each table.getAllLeafColumns().filter((c) => c.getCanHide()) as column (column.id)}
						<DropdownMenu.CheckboxItem
							checked={column.getIsVisible()}
							onCheckedChange={(v) => column.toggleVisibility(!!v)}
							class="font-mono text-[13px]"
						>
							{column.id}
						</DropdownMenu.CheckboxItem>
					{/each}
				</DropdownMenu.Group>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>

	<Table.Root class={cn('transition-opacity', dim && 'opacity-50')}>
		<Table.Header>
			{#each table.getHeaderGroups() as group (group.id)}
				<Table.Row class="border-rule hover:bg-transparent">
					{#each group.headers as header (header.id)}
						{@const id = header.column.id}
						{@const sorted = header.column.getIsSorted()}
						{@const label = header.column.columnDef.header as string}
						<Table.Head
							aria-sort={sorted ? (sorted === 'asc' ? 'ascending' : 'descending') : undefined}
							class={cn('text-muted-foreground h-9 text-xs font-normal whitespace-nowrap', cellBase, numeric.has(id) && 'text-right')}
						>
							{#if sortable.has(id)}
								<button
									type="button"
									onclick={header.column.getToggleSortingHandler()}
									title="Sort. Shift-click to sort by more than one column"
									class={cn(
										'hover:text-foreground focus-visible:ring-ring/50 inline-flex items-center gap-1 rounded transition-colors focus-visible:ring-2 focus-visible:outline-none',
										sorted && 'text-foreground font-medium',
										numeric.has(id) && 'flex-row-reverse'
									)}
								>
									{label}
									{#if sorted === 'asc'}<ArrowUpIcon class="size-3.5" />{:else if sorted === 'desc'}<ArrowDownIcon class="size-3.5" />{/if}
								</button>
							{:else}
								{label}
							{/if}
						</Table.Head>
					{/each}
				</Table.Row>
			{/each}
		</Table.Header>
		<Table.Body>
			{#if !result}
				{#each Array.from({ length: 10 }, (_, i) => i) as i (i)}
					<Table.Row class="border-rule">
						{#each visible as c (c.id)}
							<Table.Cell class={cn('h-10', cellBase)}><Skeleton class="h-3.5 w-full max-w-40" /></Table.Cell>
						{/each}
					</Table.Row>
				{/each}
			{:else if table.getRowModel().rows.length === 0}
				<Table.Row class="hover:bg-transparent">
					<Table.Cell colspan={visible.length}>
						<Empty.Root class="py-16">
							<Empty.Header>
								<Empty.Media variant="icon"><SearchXIcon /></Empty.Media>
								<Empty.Title>No posts match</Empty.Title>
								<Empty.Description>Loosen a condition, or switch a group from and to or.</Empty.Description>
							</Empty.Header>
						</Empty.Root>
					</Table.Cell>
				</Table.Row>
			{:else}
				{#each table.getRowModel().rows as row (row.id)}
					<Table.Row class="border-rule">
						{#each row.getVisibleCells() as cell (cell.id)}
							{@const id = cell.column.id}
							{@const value = cell.getValue()}
							<Table.Cell
								class={cn(
									'h-10 text-[13px] tabular-nums',
									cellBase,
									numeric.has(id) && 'text-right',
									id === 'title' ? 'max-w-80 truncate font-medium' : 'whitespace-nowrap'
								)}
							>
								{#if value == null}
									<span class="text-faint">—</span>
								{:else if id === 'status'}
									<span class={cn('inline-flex h-5 flex-none items-center rounded px-1.5 text-xs font-medium whitespace-nowrap', statusPill[String(value)])}
										>{value}</span
									>
								{:else if id === 'id'}
									<span class="text-muted-foreground font-mono text-xs">{value}</span>
								{:else if id === 'published'}
									<span class={value ? '' : 'text-muted-foreground'}>{value ? 'Yes' : 'No'}</span>
								{:else}
									{formatCell(value, id)}
								{/if}
							</Table.Cell>
						{/each}
					</Table.Row>
				{/each}
			{/if}
		</Table.Body>
	</Table.Root>

	<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6">
		<div class="text-muted-foreground flex items-center gap-2 text-[13px]">
			Rows per page
			<Select.Root type="single" value={String(pagination.pageSize)} onValueChange={(v) => table.setPageSize(Number(v))}>
				<Select.Trigger size="sm" class="w-18 tabular-nums" aria-label="Rows per page">{pagination.pageSize}</Select.Trigger>
				<Select.Content>
					<Select.Group>
						{#each [10, 20, 50, 100] as size (size)}
							<Select.Item value={String(size)} label={String(size)}>{size}</Select.Item>
						{/each}
					</Select.Group>
				</Select.Content>
			</Select.Root>
		</div>
		<div class="flex items-center gap-1">
			{#if cursor}
				<span class="text-muted-foreground mr-2 text-[13px]">Keyset page</span>
				<Button variant="outline" size="icon-sm" onclick={() => pg.store.update({ cursor: undefined })} aria-label="First page">
					<ChevronsLeftIcon />
				</Button>
				<Button variant="outline" size="icon-sm" disabled={!result?.prev} onclick={() => pg.store.update({ cursor: result?.prev })} aria-label="Previous page">
					<ChevronLeftIcon />
				</Button>
				<Button variant="outline" size="icon-sm" disabled={!result?.next} onclick={nextCursor} aria-label="Next page">
					<ChevronRightIcon />
				</Button>
			{:else}
				<Button variant="ghost" size="sm" class="mr-1" disabled={!result?.next} onclick={nextCursor} title="Next page with a keyset cursor instead of an offset">
					Cursor <ChevronRightIcon data-icon="inline-end" />
				</Button>
				<span class="text-muted-foreground mr-2 text-[13px] tabular-nums">
					Page {formatCount(pagination.pageIndex + 1)} of {formatCount(Math.max(table.getPageCount(), 1))}
				</span>
				<Button variant="outline" size="icon-sm" disabled={!table.getCanPreviousPage()} onclick={() => table.firstPage()} aria-label="First page">
					<ChevronsLeftIcon />
				</Button>
				<Button variant="outline" size="icon-sm" disabled={!table.getCanPreviousPage()} onclick={() => table.previousPage()} aria-label="Previous page">
					<ChevronLeftIcon />
				</Button>
				<Button variant="outline" size="icon-sm" disabled={!table.getCanNextPage()} onclick={() => table.nextPage()} aria-label="Next page">
					<ChevronRightIcon />
				</Button>
				<Button variant="outline" size="icon-sm" disabled={!table.getCanNextPage()} onclick={() => table.lastPage()} aria-label="Last page">
					<ChevronsRightIcon />
				</Button>
			{/if}
		</div>
	</div>
</div>
