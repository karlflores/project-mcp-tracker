import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { StatusBadge } from './StatusBadge'

describe('StatusBadge', () => {
  it.each([
    ['not_started', 'Not Started'],
    ['in_progress', 'In Progress'],
    ['completed',   'Completed'],
    ['failed',      'Failed'],
    ['planned',     'Planned'],
    ['blocked',     'Blocked'],
    ['active',      'Active'],
  ] as const)('renders label for status "%s"', (status, expectedLabel) => {
    render(<StatusBadge status={status} />)
    expect(screen.getByText(expectedLabel)).toBeInTheDocument()
  })

  it('sets data-status attribute', () => {
    render(<StatusBadge status="completed" />)
    expect(screen.getByText('Completed')).toHaveAttribute('data-status', 'completed')
  })
})
