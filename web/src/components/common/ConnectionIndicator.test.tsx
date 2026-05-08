import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { ConnectionIndicator } from './ConnectionIndicator'

describe('ConnectionIndicator', () => {
  it('shows "Live" when connected', () => {
    render(<ConnectionIndicator status="connected" />)
    expect(screen.getByText('Live')).toBeInTheDocument()
  })

  it('shows "Reconnecting" when reconnecting', () => {
    render(<ConnectionIndicator status="reconnecting" />)
    expect(screen.getByText('Reconnecting')).toBeInTheDocument()
  })

  it('shows "Offline" when disconnected', () => {
    render(<ConnectionIndicator status="disconnected" />)
    expect(screen.getByText('Offline')).toBeInTheDocument()
  })
})
