interface ImportMetaEnv {
  /** Set for the static build: where urlq.wasm and wasm_exec.js are, relative to the page. */
  readonly VITE_URLQ_ENGINE?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

declare module '*.sql?raw' {
  const sql: string
  export default sql
}
