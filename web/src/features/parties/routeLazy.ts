// T-003-F203 (003/DD-F14): load S-21 when the agenda warms its route chunk.
export const partyNewPageLazy = async () => ({
  Component: (await import('./PartyNewPage')).PartyNewPage,
})
