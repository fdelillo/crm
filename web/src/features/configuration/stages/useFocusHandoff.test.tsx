import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useRef, useState } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { useFocusHandoff } from './useFocusHandoff'

// T-002-F202 (INV-F6, §18 "Lista no confirmada"; PR #79 review 3): who owns the focus is followed with
// events, because a browser drops the focus of a button that gets disabled.
function Harness({ onGone }: { onGone: () => void }) {
  const [shown, setShown] = useState(true)
  const ref = useRef<HTMLDivElement>(null)
  useFocusHandoff(ref, onGone)
  return (
    <div>
      {shown && (
        <div ref={ref}>
          <button type="button">Dentro</button>
        </div>
      )}
      <button type="button" onClick={() => setShown(false)}>
        Quitar
      </button>
      <button type="button">Otro</button>
      <div role="dialog" tabIndex={-1}>
        Contenedor
      </div>
      <p>Texto suelto</p>
    </div>
  )
}

const remove = () => act(() => screen.getByText('Quitar').click())

describe('useFocusHandoff', () => {
  it('calls onGone when the element goes away after the focus fell to <body>', async () => {
    const onGone = vi.fn()
    render(<Harness onGone={onGone} />)
    act(() => screen.getByRole('button', { name: 'Dentro' }).focus())
    act(() => screen.getByRole('button', { name: 'Dentro' }).blur())
    remove()
    expect(onGone).toHaveBeenCalledTimes(1)
  })

  it('keeps the ownership when the focus falls to a container with tabIndex -1', () => {
    const onGone = vi.fn()
    render(<Harness onGone={onGone} />)
    act(() => screen.getByRole('button', { name: 'Dentro' }).focus())
    act(() => screen.getByRole('dialog').focus())
    remove()
    expect(onGone).toHaveBeenCalledTimes(1)
  })

  it('does not call onGone when the person chose another control', async () => {
    const onGone = vi.fn()
    render(<Harness onGone={onGone} />)
    act(() => screen.getByRole('button', { name: 'Dentro' }).focus())
    act(() => screen.getByRole('button', { name: 'Otro' }).focus())
    act(() => screen.getByRole('button', { name: 'Otro' }).blur())
    remove()
    expect(onGone).not.toHaveBeenCalled()
  })

  it('does not call onGone when the element never had the focus', () => {
    const onGone = vi.fn()
    render(<Harness onGone={onGone} />)
    remove()
    expect(onGone).not.toHaveBeenCalled()
  })

  it('does not call onGone after the person pressed outside, even if the focus fell to <body>', async () => {
    const user = userEvent.setup()
    const onGone = vi.fn()
    render(<Harness onGone={onGone} />)
    await user.click(screen.getByRole('button', { name: 'Dentro' }))
    await user.click(screen.getByText('Texto suelto'))
    expect(document.body).toHaveFocus()
    remove()
    expect(onGone).not.toHaveBeenCalled()
  })
})
