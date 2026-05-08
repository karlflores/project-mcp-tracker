import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { EmptyState } from './EmptyState'

describe('EmptyState', () => {
  it('renders title', () => {
    render(<EmptyState title="Nothing here yet" />)
    expect(screen.getByText('Nothing here yet')).toBeInTheDocument()
  })

  it('renders description when provided', () => {
    render(<EmptyState title="Empty" description="Add something to get started" />)
    expect(screen.getByText('Add something to get started')).toBeInTheDocument()
  })

  it('renders action button and calls onClick', async () => {
    const handler = vi.fn()
    render(<EmptyState title="Empty" action={{ label: 'Add item', onClick: handler }} />)
    await userEvent.click(screen.getByRole('button', { name: 'Add item' }))
    expect(handler).toHaveBeenCalledOnce()
  })

  it('does not render action button when not provided', () => {
    render(<EmptyState title="Empty" />)
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })
})
