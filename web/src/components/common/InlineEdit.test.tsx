import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { InlineEdit } from './InlineEdit'

describe('InlineEdit', () => {
  it('renders value as text initially', () => {
    render(<InlineEdit value="My task" onChange={vi.fn()} />)
    expect(screen.getByText('My task')).toBeInTheDocument()
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
  })

  it('enters edit mode on click', async () => {
    render(<InlineEdit value="My task" onChange={vi.fn()} />)
    await userEvent.click(screen.getByText('My task'))
    expect(screen.getByRole('textbox')).toBeInTheDocument()
  })

  it('commits value on Enter', async () => {
    const onChange = vi.fn()
    render(<InlineEdit value="My task" onChange={onChange} />)
    await userEvent.click(screen.getByText('My task'))
    const input = screen.getByRole('textbox')
    await userEvent.clear(input)
    await userEvent.type(input, 'Updated task')
    await userEvent.keyboard('{Enter}')
    expect(onChange).toHaveBeenCalledWith('Updated task')
  })

  it('cancels edit on Escape and reverts to original value', async () => {
    const onChange = vi.fn()
    render(<InlineEdit value="My task" onChange={onChange} />)
    await userEvent.click(screen.getByText('My task'))
    const input = screen.getByRole('textbox')
    await userEvent.clear(input)
    await userEvent.type(input, 'changed')
    await userEvent.keyboard('{Escape}')
    expect(onChange).not.toHaveBeenCalled()
    expect(screen.getByText('My task')).toBeInTheDocument()
  })
})
