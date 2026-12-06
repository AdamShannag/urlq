/** The urlq mark: a filter narrowing three rows down to one. */
export function Mark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" aria-hidden className={className}>
      <rect width="32" height="32" rx="8" className="fill-hue" />
      <rect x="7" y="9" width="18" height="3.5" rx="1.75" fill="#fff" />
      <rect x="7" y="14.25" width="12" height="3.5" rx="1.75" fill="#fff" />
      <rect x="7" y="19.5" width="6" height="3.5" rx="1.75" fill="#fff" />
    </svg>
  )
}
