import { curl, curlNote, type Adapter } from '@urlq-demo/shared'
import { CopyButton } from '@/components/CopyButton'

export function CurlView({ adapter, search }: { adapter: Adapter; search: string }) {
  const command = curl(adapter, search, location.origin)
  return (
    <section className="flex flex-col gap-2 px-6 py-5">
      <div className="flex h-6 items-center gap-2">
        <h3 className="text-sm font-semibold">Call the API yourself</h3>
        <span className="truncate text-[13px] text-faint">{curlNote}</span>
        <span className="ml-auto">
          <CopyButton text={command} label="Copy" />
        </span>
      </div>
      <pre className="code whitespace-pre-wrap break-all">{command}</pre>
    </section>
  )
}
