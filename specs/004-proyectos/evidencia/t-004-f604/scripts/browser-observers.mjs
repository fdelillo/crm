// T-004-F604: injected only by the evidence harness, never by application code.
export function installObservers({ stages, variant }) {
  const state = (window.__projectPerformance = {
    renders: {},
    events: [],
    feedback: [],
    arm: null,
    pending: [],
  })
  const visible = (element) =>
    element instanceof Element && element.getClientRects().length > 0
  const frames = (done) =>
    requestAnimationFrame(() =>
      requestAnimationFrame(() => done(performance.now())),
    )
  const scan = () => {
    const columns =
      variant === 'list' ? [{ id: 'list', name: 'Resultados' }] : stages
    for (const stage of columns) {
      if (state.renders[stage.id]) continue
      const list = [...document.querySelectorAll('ul')].find((element) => {
        const label =
          element.getAttribute('aria-label') ??
          document.getElementById(element.getAttribute('aria-labelledby'))
            ?.textContent
        return label?.trim() === stage.name && visible(element)
      })
      if (
        !list ||
        list.children.length !== 20 ||
        list.querySelectorAll(':scope > li > a[href^="/projects/"]').length !==
          20
      )
        continue
      const resource = performance
        .getEntriesByType('resource')
        .find((entry) => {
          const url = new URL(entry.name)
          return (
            url.pathname === '/api/v1/projects' &&
            (url.searchParams.get('stage_id') ?? 'list') === stage.id &&
            url.searchParams.get('offset') === '0'
          )
        })
      if (!resource || !resource.responseEnd) continue
      state.renders[stage.id] = { pending: true }
      frames((paint) => {
        state.renders[stage.id] = {
          responseEndMs: resource.responseEnd,
          paintApproximationMs: paint,
          renderMs: paint - resource.responseEnd,
          query:
            new URL(resource.name).pathname + new URL(resource.name).search,
          rows: 20,
        }
      })
    }
    for (const pending of state.pending) {
      if (pending.scheduled) continue
      const action = pending.action
      const indicator =
        action === 'typing'
          ? [...document.querySelectorAll('span')].some(
              (e) => visible(e) && e.textContent.trim() === 'Buscando…',
            )
          : action === 'filter'
            ? pending.target instanceof HTMLSelectElement &&
              visible(pending.target) &&
              pending.target.value !== pending.previousValue
            : action === 'dialog'
              ? [...document.querySelectorAll('[role="dialog"]')].some(visible)
              : [...document.querySelectorAll('button')].some(
                  (e) => visible(e) && e.textContent.trim() === 'Agregando…',
                )
      if (!indicator) continue
      pending.scheduled = true
      frames((paint) =>
        state.feedback.push({
          action,
          eventStartMs: pending.start,
          paintApproximationMs: paint,
          feedbackMs: paint - pending.start,
        }),
      )
    }
  }
  new MutationObserver(scan).observe(document, {
    subtree: true,
    childList: true,
    attributes: true,
    characterData: true,
  })
  new PerformanceObserver(scan).observe({ type: 'resource', buffered: true })
  for (const type of ['keydown', 'input', 'change', 'click'])
    document.addEventListener(
      type,
      (event) => {
        if (!state.arm) return
        if (type === 'input' || type === 'change') {
          scan()
          return
        }
        const target = event.target
        const action = state.arm.action
        const matched =
          action === 'typing'
            ? type === 'keydown' &&
              event.key.length === 1 &&
              !event.ctrlKey &&
              !event.metaKey &&
              !event.altKey &&
              target instanceof HTMLInputElement &&
              target.type === 'search'
            : action === 'filter'
              ? type === 'keydown' &&
                !['Shift', 'Control', 'Alt', 'Meta', 'Tab', 'Escape'].includes(
                  event.key,
                ) &&
                target instanceof HTMLSelectElement
              : type === 'click' &&
                target instanceof Element &&
                !!target.closest('button')
        if (!matched) return
        state.pending.push({
          action,
          target,
          key: type === 'keydown' ? event.key : null,
          start: event.timeStamp,
          previousValue:
            target instanceof HTMLSelectElement ? target.value : null,
          scheduled: false,
        })
        queueMicrotask(scan)
      },
      true,
    )
  state.eventTimingSupported =
    PerformanceObserver.supportedEntryTypes.includes('event')
  if (state.eventTimingSupported)
    new PerformanceObserver((list) => {
      for (const entry of list.getEntries())
        if (
          state.arm &&
          entry.interactionId > 0 &&
          entry.startTime >= state.arm.start
        ) {
          state.events.push({
            interactionId: entry.interactionId,
            name: entry.name,
            duration: entry.duration,
            startTime: entry.startTime,
          })
        }
    }).observe({ type: 'event', buffered: true, durationThreshold: 16 })
}
