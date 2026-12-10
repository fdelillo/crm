// T-004-F102 (004/§21): the list warms the chunk of the create screen once it is on screen.
export const projectNewPageLazy = async () => ({
  Component: (await import('./ProjectNewPage')).ProjectNewPage,
})
