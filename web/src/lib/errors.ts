/** The code Go puts before a Whiteboard error: "unavailable", "nofolder", "badpath". */
export function errorCode(e: unknown): string {
  const m = e instanceof Error ? e.message : String(e)
  return /^([a-z]+):/.exec(m)?.[1] ?? ''
}
