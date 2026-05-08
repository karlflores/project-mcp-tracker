import { describe, it, expect, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { useTheme } from './useTheme'
import { useUiStore } from '@/store/uiStore'

beforeEach(() => {
  useUiStore.setState({ theme: 'light' })
  document.documentElement.classList.remove('dark')
})

describe('useTheme', () => {
  it('applies dark class to documentElement when theme is dark', () => {
    useUiStore.setState({ theme: 'dark' })
    renderHook(() => useTheme())
    expect(document.documentElement.classList.contains('dark')).toBe(true)
  })

  it('removes dark class when theme is light', () => {
    document.documentElement.classList.add('dark')
    useUiStore.setState({ theme: 'light' })
    renderHook(() => useTheme())
    expect(document.documentElement.classList.contains('dark')).toBe(false)
  })

  it('toggleTheme switches from light to dark', () => {
    const { result } = renderHook(() => useTheme())
    act(() => result.current.toggleTheme())
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    expect(result.current.theme).toBe('dark')
  })

  it('toggleTheme switches from dark to light', () => {
    useUiStore.setState({ theme: 'dark' })
    const { result } = renderHook(() => useTheme())
    act(() => result.current.toggleTheme())
    expect(document.documentElement.classList.contains('dark')).toBe(false)
    expect(result.current.theme).toBe('light')
  })
})
