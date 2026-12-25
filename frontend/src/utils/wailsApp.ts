export function getWailsApp(): Record<string, any> | null {
  const w = typeof window !== 'undefined' ? (window as any) : null
  return w?.go?.main?.App || null
}
