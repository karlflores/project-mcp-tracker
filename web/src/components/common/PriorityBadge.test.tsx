import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { PriorityBadge } from './PriorityBadge'

describe('PriorityBadge', () => {
  it.each([
    ['low',      'Low'],
    ['medium',   'Medium'],
    ['high',     'High'],
    ['critical', 'Critical'],
  ] as const)('renders label for priority "%s"', (priority, expectedLabel) => {
    render(<PriorityBadge priority={priority} />)
    expect(screen.getByText(expectedLabel)).toBeInTheDocument()
  })

  it('sets data-priority attribute', () => {
    render(<PriorityBadge priority="high" />)
    expect(screen.getByText('High')).toHaveAttribute('data-priority', 'high')
  })
})
