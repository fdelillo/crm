// T-004-F602 (NFR-F7, DD-F23): whether the last input was a key or a pointer, for the whole page. One record
// from the start, so that a field that mounts and takes the focus after a key also knows about that key.
let keyboard = false

document.addEventListener('keydown', () => (keyboard = true), true)
document.addEventListener('pointerdown', () => (keyboard = false), true)

export function lastInputWasKeyboard() {
  return keyboard
}
