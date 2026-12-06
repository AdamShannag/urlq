import type { Schema } from '@adamshannag/urlq'
import { bindTable } from '@adamshannag/urlq-tanstack'
import {
  columnFilteringFeature,
  columnVisibilityFeature,
  rowPaginationFeature,
  rowSortingFeature,
  tableFeatures,
  useTable,
  type ColumnDef,
} from '@tanstack/react-table'
import { columns, formatCell, formatCount } from '@urlq-demo/shared'
import {
  ArrowDownIcon,
  ArrowUpIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronsLeftIcon,
  ChevronsRightIcon,
  Columns3Icon,
  SearchXIcon,
} from 'lucide-react'
import { useMemo } from 'react'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger } from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import type { Playground } from '@/lib/playground'
import { cn } from '@/lib/utils'

type Row = Record<string, unknown>

const features = tableFeatures({
  rowSortingFeature,
  columnVisibilityFeature,
  columnFilteringFeature,
  rowPaginationFeature,
})

const defs: ColumnDef<typeof features, Row>[] = columns.map((c) => ({
  id: c.field,
  header: c.label,
  accessorFn: (row: Row) => row[c.field],
  enableHiding: c.field !== 'id',
}))

const noRows: Row[] = []
const numeric = new Set(columns.filter((c) => c.align === 'end').map((c) => c.field))

const statusPill: Record<string, string> = {
  published: 'bg-pill-positive text-pill-positive-ink',
  draft: 'bg-pill-warning text-pill-warning-ink',
  archived: 'bg-pill-neutral text-pill-neutral-ink',
}

function Cell({ id, value }: { id: string; value: unknown }) {
  if (value == null) return <span className="text-faint">—</span>
  if (id === 'status') {
    return (
      <span className={cn('inline-flex h-5 flex-none items-center rounded px-1.5 text-xs font-medium whitespace-nowrap', statusPill[String(value)])}>
        {String(value)}
      </span>
    )
  }
  if (id === 'id') return <span className="font-mono text-xs text-muted-foreground">{String(value)}</span>
  if (id === 'published') return <span className={value ? '' : 'text-muted-foreground'}>{value ? 'Yes' : 'No'}</span>
  return <>{formatCell(value, id)}</>
}

export function Results({ pg, schema }: { pg: Playground; schema: Schema }) {
  const { store } = pg.urlq
  const bound = useMemo(
    () => bindTable(store, { columns: columns.map((c) => c.field), pageSize: schema.limit }),
    [store, schema.limit],
  )
  const sortable = useMemo(() => new Set(schema.fields.filter((f) => f.sortable).map((f) => f.name)), [schema])
  const result = pg.result

  const table = useTable({
    features,
    columns: defs,
    data: result?.rows ?? noRows,
    rowCount: result?.total ?? 0,
    getRowId: (row) => String(row.id),
    enableMultiSort: true,
    isMultiSortEvent: (e) => (e as MouseEvent).shiftKey,
    ...bound,
  })

  const { pageIndex, pageSize } = bound.state.pagination
  const total = result?.total ?? 0
  const first = Math.min(pageIndex * pageSize + 1, total)
  const last = Math.min((pageIndex + 1) * pageSize, total)
  const pages = Math.max(table.getPageCount(), 1)
  const visible = table.getVisibleLeafColumns()
  const cursor = pg.urlq.query.cursor
  const nextCursor = () => store.update({ cursor: result?.next, offset: undefined })

  return (
    <div className="flex min-w-0 flex-col">
      <div className="flex h-12 items-center justify-between gap-3 px-4 sm:px-6">
        <p className="text-[13px] text-muted-foreground tabular-nums">
          {result ? (
            total && cursor ? (
              <>
                <span className="text-foreground">{formatCount(result.rows.length)}</span> posts on this keyset page
              </>
            ) : total ? (
              <>
                <span className="text-foreground">
                  {formatCount(first)}–{formatCount(last)}
                </span>{' '}
                of {formatCount(total)} posts
              </>
            ) : (
              'No posts'
            )
          ) : (
            'Loading posts…'
          )}
        </p>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="outline" size="sm">
              <Columns3Icon data-icon="inline-start" />
              Columns
              <span className="text-faint tabular-nums">{visible.length}</span>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-56">
            <DropdownMenuGroup>
              <DropdownMenuLabel className="font-normal text-muted-foreground">
                Sent to the server as <span className="font-mono text-foreground">fields=</span>
              </DropdownMenuLabel>
              {table
                .getAllLeafColumns()
                .filter((c) => c.getCanHide())
                .map((column) => (
                  <DropdownMenuCheckboxItem
                    key={column.id}
                    checked={column.getIsVisible()}
                    onCheckedChange={(v) => column.toggleVisibility(!!v)}
                    onSelect={(e) => e.preventDefault()}
                    className="font-mono text-[13px]"
                  >
                    {column.id}
                  </DropdownMenuCheckboxItem>
                ))}
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <Table className={cn('transition-opacity', ((pg.loading && result) || pg.error) && 'opacity-50')}>
        <TableHeader>
          {table.getHeaderGroups().map((group) => (
            <TableRow key={group.id} className="border-rule hover:bg-transparent">
              {group.headers.map((header) => {
                const id = header.column.id
                const sorted = header.column.getIsSorted()
                const label = header.column.columnDef.header as string
                const end = numeric.has(id)
                return (
                  <TableHead
                    key={header.id}
                    aria-sort={sorted ? (sorted === 'asc' ? 'ascending' : 'descending') : undefined}
                    className={cn('h-9 text-xs font-normal whitespace-nowrap text-muted-foreground first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6', end && 'text-right')}
                  >
                    {sortable.has(id) ? (
                      <button
                        type="button"
                        onClick={header.column.getToggleSortingHandler()}
                        title="Sort. Shift-click to sort by more than one column"
                        className={cn(
                          'inline-flex items-center gap-1 rounded transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none',
                          sorted && 'font-medium text-foreground',
                          end && 'flex-row-reverse',
                        )}
                      >
                        {label}
                        {sorted === 'asc' && <ArrowUpIcon className="size-3.5" />}
                        {sorted === 'desc' && <ArrowDownIcon className="size-3.5" />}
                      </button>
                    ) : (
                      label
                    )}
                  </TableHead>
                )
              })}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody>
          {!result ? (
            Array.from({ length: 10 }, (_, i) => (
              <TableRow key={i} className="border-rule">
                {visible.map((c) => (
                  <TableCell key={c.id} className="h-10 first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6">
                    <Skeleton className="h-3.5 w-full max-w-40" />
                  </TableCell>
                ))}
              </TableRow>
            ))
          ) : table.getRowModel().rows.length === 0 ? (
            <TableRow className="hover:bg-transparent">
              <TableCell colSpan={visible.length}>
                <Empty className="py-16">
                  <EmptyHeader>
                    <EmptyMedia variant="icon">
                      <SearchXIcon />
                    </EmptyMedia>
                    <EmptyTitle>No posts match</EmptyTitle>
                    <EmptyDescription>Loosen a condition, or switch a group from and to or.</EmptyDescription>
                  </EmptyHeader>
                </Empty>
              </TableCell>
            </TableRow>
          ) : (
            table.getRowModel().rows.map((row) => (
              <TableRow key={row.id} className="border-rule">
                {row.getVisibleCells().map((cell) => {
                  const id = cell.column.id
                  return (
                    <TableCell
                      key={cell.id}
                      className={cn(
                        'h-10 text-[13px] tabular-nums first:pl-4 last:pr-4 sm:first:pl-6 sm:last:pr-6',
                        numeric.has(id) && 'text-right',
                        id === 'title' && 'max-w-80 truncate font-medium',
                        id !== 'title' && 'whitespace-nowrap',
                      )}
                    >
                      <Cell id={id} value={cell.getValue()} />
                    </TableCell>
                  )
                })}
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>

      <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <div className="flex items-center gap-2 text-[13px] text-muted-foreground">
          Rows per page
          <Select value={String(pageSize)} onValueChange={(v) => table.setPageSize(Number(v))}>
            <SelectTrigger size="sm" className="w-18 tabular-nums" aria-label="Rows per page">
              {pageSize}
            </SelectTrigger>
            <SelectContent position="popper">
              <SelectGroup>
                {[10, 20, 50, 100].map((size) => (
                  <SelectItem key={size} value={String(size)}>
                    {size}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
        <div className="flex items-center gap-1">
          {cursor ? (
            <>
              <span className="mr-2 text-[13px] text-muted-foreground">Keyset page</span>
              <Button variant="outline" size="icon-sm" onClick={() => store.update({ cursor: undefined })} aria-label="First page">
                <ChevronsLeftIcon />
              </Button>
              <Button variant="outline" size="icon-sm" disabled={!result?.prev} onClick={() => store.update({ cursor: result?.prev })} aria-label="Previous page">
                <ChevronLeftIcon />
              </Button>
              <Button variant="outline" size="icon-sm" disabled={!result?.next} onClick={nextCursor} aria-label="Next page">
                <ChevronRightIcon />
              </Button>
            </>
          ) : (
            <>
              <Button variant="ghost" size="sm" className="mr-1" disabled={!result?.next} onClick={nextCursor} title="Next page with a keyset cursor instead of an offset">
                Cursor <ChevronRightIcon data-icon="inline-end" />
              </Button>
              <span className="mr-2 text-[13px] text-muted-foreground tabular-nums">
                Page {formatCount(pageIndex + 1)} of {formatCount(pages)}
              </span>
              <Button variant="outline" size="icon-sm" disabled={!table.getCanPreviousPage()} onClick={() => table.firstPage()} aria-label="First page">
                <ChevronsLeftIcon />
              </Button>
              <Button variant="outline" size="icon-sm" disabled={!table.getCanPreviousPage()} onClick={() => table.previousPage()} aria-label="Previous page">
                <ChevronLeftIcon />
              </Button>
              <Button variant="outline" size="icon-sm" disabled={!table.getCanNextPage()} onClick={() => table.nextPage()} aria-label="Next page">
                <ChevronRightIcon />
              </Button>
              <Button variant="outline" size="icon-sm" disabled={!table.getCanNextPage()} onClick={() => table.lastPage()} aria-label="Last page">
                <ChevronsRightIcon />
              </Button>
            </>
          )}
        </div>
      </div>
    </div>
  )
}
