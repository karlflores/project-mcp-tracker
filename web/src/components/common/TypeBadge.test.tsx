import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { TypeBadge } from './TypeBadge'

describe('TypeBadge', () => {
  it('renders [FEATURE] for type feature', () => {
    render(<TypeBadge type="feature" />)
    expect(screen.getByText('[FEATURE]')).toBeInTheDocument()
  })

  it('renders [PHASE] for type phase', () => {
    render(<TypeBadge type="phase" />)
    expect(screen.getByText('[PHASE]')).toBeInTheDocument()
  })
})
