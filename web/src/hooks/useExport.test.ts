import { describe, it, expect, vi, beforeAll, afterAll, afterEach, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { makeWrapper } from '../../tests/unit/wrapper'
import { useExport } from './useExport'

const server = setupServer(
  http.get('http://localhost:8080/api/v1/projects/proj-1/export', () =>
    HttpResponse.json({ data: '# My Project\n\nContent here.', error: null }),
  ),
)

beforeAll(() => server.listen())
afterEach(() => server.resetHandlers())
afterAll(() => server.close())

describe('useExport', () => {
  beforeEach(() => {
    vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:mock')
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
  })

  it('triggers a download with the correct filename', async () => {
    const clickSpy = vi.fn()
    const appendSpy = vi.spyOn(document.body, 'appendChild').mockImplementation((el) => {
      if (el instanceof HTMLAnchorElement) {
        clickSpy(el.download)
        // prevent actual navigation
        vi.spyOn(el, 'click').mockImplementation(() => {})
      }
      return el
    })
    vi.spyOn(document.body, 'removeChild').mockImplementation((el) => el)

    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useExport('proj-1', 'My Project'), { wrapper })

    await act(async () => {
      await result.current.mutateAsync()
    })

    expect(clickSpy).toHaveBeenCalledWith('my-project.md')
    appendSpy.mockRestore()
  })

  it('uses "project.md" as fallback filename when no name provided', async () => {
    const clickSpy = vi.fn()
    const appendSpy = vi.spyOn(document.body, 'appendChild').mockImplementation((el) => {
      if (el instanceof HTMLAnchorElement) {
        clickSpy(el.download)
        vi.spyOn(el, 'click').mockImplementation(() => {})
      }
      return el
    })
    vi.spyOn(document.body, 'removeChild').mockImplementation((el) => el)

    const { wrapper } = makeWrapper()
    const { result } = renderHook(() => useExport('proj-1'), { wrapper })

    await act(async () => {
      await result.current.mutateAsync()
    })

    expect(clickSpy).toHaveBeenCalledWith('project.md')
    appendSpy.mockRestore()
  })
})
