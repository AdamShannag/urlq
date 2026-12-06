import { formatCount, inBrowser } from '@urlq-demo/shared'
import { ServerOffIcon } from 'lucide-react'
import { useState } from 'react'
import { CurlView } from '@/components/CurlView'
import { FilterBuilder } from '@/components/filter/FilterBuilder'
import { MobileBar } from '@/components/MobileBar'
import { ParsedView } from '@/components/ParsedView'
import { QueryEditor } from '@/components/QueryEditor'
import { Results } from '@/components/Results'
import { Sidebar } from '@/components/Sidebar'
import { SqlView } from '@/components/SqlView'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { Spinner } from '@/components/ui/spinner'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { usePlayground, type Playground } from '@/lib/playground'

const tabClass = 'flex-none px-0 after:bottom-[-1px] focus-visible:border-transparent focus-visible:ring-2 focus-visible:ring-ring/40 focus-visible:outline-none'

function Summary({ pg }: { pg: Playground }) {
  const { result } = pg
  if (!result) {
    if (!inBrowser || pg.error) return <Skeleton className="h-4 w-72" />
    return <p className="text-[13px] text-muted-foreground">Starting Postgres in your browser…</p>
  }
  if (pg.error) return <p className="text-[13px] text-muted-foreground">Showing the last query that ran until this one is fixed.</p>
  const filtered = pg.urlq.query.filter !== undefined
  return (
    <p className="text-[13px] text-muted-foreground tabular-nums">
      <span className="text-foreground">
        {pg.urlq.query.cursor
          ? `${formatCount(result.total)} posts from the cursor on`
          : filtered
            ? `${formatCount(result.total)} posts match`
            : `All ${formatCount(result.total)} posts`}
      </span>
      {' · '}page and count in {result.ms} ms through <span className="font-mono text-foreground">{result.adapter}</span>
    </p>
  )
}

export function App() {
  const pg = usePlayground()
  const { schema, result } = pg
  const [tab, setTab] = useState('results')

  return (
    <div className="flex min-h-svh bg-ground">
      <Sidebar pg={pg} />
      <div className="flex min-w-0 flex-1 flex-col lg:py-2 lg:pr-2">
        <MobileBar pg={pg} />
        <main className="flex min-w-0 flex-1 flex-col bg-background lg:rounded-2xl lg:border">
          <header className="flex flex-col gap-4 border-b px-4 pt-5 pb-5 sm:px-6">
            <div className="flex flex-col gap-1">
              <h1 className="text-[22px] leading-7 font-semibold tracking-tight">Posts</h1>
              <Summary pg={pg} />
            </div>
            {schema ? <QueryEditor pg={pg} schema={schema} /> : <Skeleton className="h-11 w-full" />}
          </header>

          {schema ? (
            <div className="grid flex-1 lg:grid-cols-[minmax(0,22rem)_minmax(0,1fr)]">
              <aside className="border-b px-4 py-5 sm:px-6 lg:border-r lg:border-b-0">
                <div className="lg:sticky lg:top-5">
                  <FilterBuilder pg={pg} schema={schema} />
                </div>
              </aside>
              <Tabs value={tab} onValueChange={setTab} className="min-w-0 gap-0">
                <div className="flex h-12 items-end border-b px-4 sm:px-6">
                  <TabsList variant="line" className="h-10 gap-4 p-0">
                    <TabsTrigger value="results" className={tabClass}>
                      Results
                      {pg.loading ? (
                        <Spinner className="size-3 text-faint" />
                      ) : (
                        result && <span className="text-xs font-normal text-faint tabular-nums">{formatCount(result.total)}</span>
                      )}
                    </TabsTrigger>
                    <TabsTrigger value="sql" className={tabClass}>
                      SQL
                    </TabsTrigger>
                    <TabsTrigger value="parsed" className={tabClass}>
                      Parsed
                    </TabsTrigger>
                    <TabsTrigger value="curl" className={tabClass}>
                      curl
                    </TabsTrigger>
                  </TabsList>
                </div>
                <TabsContent value="results" className="min-w-0">
                  <Results pg={pg} schema={schema} />
                </TabsContent>
                <TabsContent value="sql">
                  {result && <SqlView page={result.page} count={result.count} adapter={result.adapter} />}
                </TabsContent>
                <TabsContent value="parsed">
                  {result && <ParsedView query={pg.urlq.query} canonical={result.canonical} server={result.filter} />}
                </TabsContent>
                <TabsContent value="curl">
                  <CurlView adapter={pg.adapter} search={pg.urlq.search} />
                </TabsContent>
              </Tabs>
            </div>
          ) : pg.error ? (
            <Empty className="flex-1">
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <ServerOffIcon />
                </EmptyMedia>
                <EmptyTitle>{inBrowser ? "The playground couldn't start" : "The API isn't answering"}</EmptyTitle>
                <EmptyDescription>
                  {inBrowser ? (
                    <>It runs Go as WebAssembly and Postgres in your browser, which needs a recent browser. ({pg.error.message})</>
                  ) : (
                    <>
                      Run <code className="font-mono">docker compose up</code> in <code className="font-mono">examples/</code>, or start
                      the Go server on port 8080. ({pg.error.message})
                    </>
                  )}
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          ) : (
            <div className="grid flex-1 gap-6 p-6 lg:grid-cols-[22rem_1fr]">
              <Skeleton className="h-64" />
              <Skeleton className="h-96" />
            </div>
          )}
        </main>
      </div>
    </div>
  )
}
