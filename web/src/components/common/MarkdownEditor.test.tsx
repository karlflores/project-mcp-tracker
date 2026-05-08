import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MarkdownEditor } from './MarkdownEditor'

describe('MarkdownEditor', () => {
  it('starts in write mode showing textarea', () => {
    render(<MarkdownEditor value="hello" onChange={vi.fn()} />)
    expect(screen.getByRole('textbox')).toBeInTheDocument()
  })

  it('switches to preview and renders markdown', async () => {
    render(<MarkdownEditor value="# Title" onChange={vi.fn()} />)
    await userEvent.click(screen.getByRole('button', { name: 'Preview' }))
    expect(screen.getByRole('heading', { name: 'Title' })).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  it('switches back to write mode showing textarea with original value', async () => {
    render(<MarkdownEditor value="# Title" onChange={vi.fn()} />)
    await userEvent.click(screen.getByRole('button', { name: 'Preview' }))
    await userEvent.click(screen.getByRole('button', { name: 'Write' }))
    expect(screen.getByRole('textbox')).toHaveValue('# Title')
  })

  it('calls onChange when textarea value changes', async () => {
    const onChange = vi.fn()
    render(<MarkdownEditor value="" onChange={onChange} />)
    await userEvent.type(screen.getByRole('textbox'), 'x')
    expect(onChange).toHaveBeenCalled()
  })
})
