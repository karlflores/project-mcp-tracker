import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { LoadingSkeleton } from './LoadingSkeleton'

describe('LoadingSkeleton', () => {
  it('renders the default number of rows (3)', () => {
    const { container } = render(<LoadingSkeleton />)
    expect(container.querySelectorAll('.animate-pulse')).toHaveLength(3)
  })

  it('renders the requested number of rows', () => {
    const { container } = render(<LoadingSkeleton rows={5} />)
    expect(container.querySelectorAll('.animate-pulse')).toHaveLength(5)
  })

  it('has accessible loading label', () => {
    render(<LoadingSkeleton />)
    expect(screen.getByLabelText('loading')).toBeInTheDocument()
  })
})
