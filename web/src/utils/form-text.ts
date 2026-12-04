/** Trim explicitly selected plain-text fields without changing the form or omitted patch fields. */
export function trimTextFields<T extends object>(source: T, fields: readonly (keyof T)[]): T {
  const result = { ...source }
  for (const key of fields) {
    const value = result[key]
    if (typeof value === 'string') result[key] = value.trim() as T[typeof key]
  }
  return result
}
