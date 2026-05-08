import '@testing-library/jest-dom'

// Zustand persist middleware requires a working localStorage.
// jsdom provides window.localStorage but the object may not be writable in all
// environments — replace it with a plain in-memory implementation.
const storage: Record<string, string> = {}
Object.defineProperty(window, 'localStorage', {
  value: {
    getItem: (key: string) => storage[key] ?? null,
    setItem: (key: string, value: string) => { storage[key] = value },
    removeItem: (key: string) => { delete storage[key] },
    clear: () => { Object.keys(storage).forEach((k) => delete storage[k]) },
    get length() { return Object.keys(storage).length },
    key: (i: number) => Object.keys(storage)[i] ?? null,
  },
  writable: false,
})
