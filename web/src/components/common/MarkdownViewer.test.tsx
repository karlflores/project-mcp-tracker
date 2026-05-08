import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MarkdownViewer } from './MarkdownViewer'

describe('MarkdownViewer', () => {
  it('renders a heading from markdown', () => {
    render(<MarkdownViewer content="# Hello World" />)
    expect(screen.getByRole('heading', { name: 'Hello World' })).toBeInTheDocument()
  })

  it('renders a paragraph from markdown', () => {
    render(<MarkdownViewer content="Some paragraph text." />)
    expect(screen.getByText('Some paragraph text.')).toBeInTheDocument()
  })

  it('renders bold text', () => {
    render(<MarkdownViewer content="**bold**" />)
    expect(screen.getByText('bold').tagName).toBe('STRONG')
  })
})
