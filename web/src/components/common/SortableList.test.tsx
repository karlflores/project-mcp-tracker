import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { SortableList } from './SortableList'

const items = [
  { id: '1', name: 'Alpha' },
  { id: '2', name: 'Beta' },
  { id: '3', name: 'Gamma' },
]

describe('SortableList', () => {
  it('renders all items', () => {
    render(
      <SortableList
        items={items}
        renderItem={(item) => <div>{item.name}</div>}
        onReorder={vi.fn()}
      />,
    )
    expect(screen.getByText('Alpha')).toBeInTheDocument()
    expect(screen.getByText('Beta')).toBeInTheDocument()
    expect(screen.getByText('Gamma')).toBeInTheDocument()
  })

  it('renders empty list without crashing', () => {
    const { container } = render(
      <SortableList items={[]} renderItem={() => <div />} onReorder={vi.fn()} />,
    )
    expect(container.firstChild).toBeInTheDocument()
  })
})
