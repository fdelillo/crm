export const partyNewPageLazy = async () => ({
  Component: (await import('./PartyNewPage')).PartyNewPage,
})
