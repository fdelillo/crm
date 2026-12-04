import type { Terminology } from '@/lib/terminology'

// T-002-F502 (002/BR-F11, ui.md §14.7): the texts of S-19 that name the quote with the company's own words.
export function quoteDefaultsTexts(terms: Terminology) {
  const { quote } = terms
  return {
    title: `Condiciones de ${quote.article.theP} ${quote.lower.plural}`,
    description: `Se proponen al crear ${quote.article.a} ${quote.lower.singular}. Cambiarlas no toca las que ya creaste.`,
  }
}
