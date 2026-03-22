import { useCallback } from 'react';
import { useArticle } from '../context/ArticleContext';
import type { CreateArticleRequest, UpdateArticleRequest } from '../types/article';

export function useArticles() {
  const articleState = useArticle();

  const fetchArticles = useCallback(
    (offset?: number, limit?: number) => {
      return articleState.fetchArticles(offset, limit);
    },
    [articleState.fetchArticles]
  );

  const fetchArticle = useCallback(
    (id: number) => {
      return articleState.fetchArticle(id);
    },
    [articleState.fetchArticle]
  );

  const createArticle = useCallback(
    async (data: CreateArticleRequest) => {
      return articleState.createArticle(data);
    },
    [articleState.createArticle]
  );

  const updateArticle = useCallback(
    async (data: UpdateArticleRequest) => {
      return articleState.updateArticle(data);
    },
    [articleState.updateArticle]
  );

  const deleteArticle = useCallback(
    async (id: number) => {
      return articleState.deleteArticle(id);
    },
    [articleState.deleteArticle]
  );

  return {
    ...articleState,
    fetchArticles,
    fetchArticle,
    createArticle,
    updateArticle,
    deleteArticle,
  };
}