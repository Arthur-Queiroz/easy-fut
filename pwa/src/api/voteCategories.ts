// `GET /vote-categories` com cache em memória (as categorias só mudam com
// deploy da API).
import { ref } from 'vue'
import { api } from './client'
import type { VoteCategoryInfo } from './types'
import { VOTE_CATEGORY_DEFS } from '../lib/voteCategories'

function isCategoryList(data: unknown): data is VoteCategoryInfo[] {
  return (
    Array.isArray(data) &&
    data.length > 0 &&
    data.every((c) => c && typeof c === 'object' && typeof (c as VoteCategoryInfo).key === 'string' && typeof (c as VoteCategoryInfo).max_votes === 'number')
  )
}

// Começa com a lista estática para a tela não esperar a rede; a resposta da API, se vier
// válida, substitui (ordenada por `order`).
const categories = ref<VoteCategoryInfo[]>(VOTE_CATEGORY_DEFS)
let loading: Promise<void> | null = null

export function useVoteCategories() {
  if (!loading) {
    loading = api
      .get<VoteCategoryInfo[]>('/vote-categories')
      .then(({ data }) => {
        if (isCategoryList(data)) categories.value = [...data].sort((a, b) => a.order - b.order)
      })
      .catch(() => {
        loading = null // tenta de novo na próxima tela
      })
  }
  return categories
}
