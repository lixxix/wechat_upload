import { apiClient } from './client';
import type {
  Article,
  ArticleListResponse,
  CreateArticleRequest,
  UpdateArticleRequest,
  ApiResponse,
} from '../types/article';

export const articleApi = {
  getArticles: async (
    offset = 0,
    limit = 10
  ): Promise<ApiResponse<ArticleListResponse>> => {
    const response = await apiClient.get<ApiResponse<ArticleListResponse>>(
      '/articles',
      {
        params: { offset, limit },
      }
    );
    return response.data;
  },

  getArticle: async (id: number): Promise<ApiResponse<Article>> => {
    const response = await apiClient.get<ApiResponse<Article>>(
      `/articles/${id}`
    );
    return response.data;
  },

  createArticle: async (
    data: CreateArticleRequest
  ): Promise<ApiResponse<Article>> => {
    const response = await apiClient.post<ApiResponse<Article>>(
      '/articles',
      data
    );
    return response.data;
  },

  updateArticle: async (
    data: UpdateArticleRequest
  ): Promise<ApiResponse<Article>> => {
    const response = await apiClient.put<ApiResponse<Article>>(
      '/articles',
      data
    );
    return response.data;
  },

  deleteArticle: async (id: number): Promise<ApiResponse<null>> => {
    const response = await apiClient.delete<ApiResponse<null>>(
      `/articles/${id}`
    );
    return response.data;
  },

  publishArticle: async (data: {
    article_id: number;
    theme_id: number;
  }): Promise<{
    code: number;
    message: string;
    data: {
      media_id: string;
      draft_id: string;
      thumb_url: string;
      image_count: number;
      is_update: boolean;
    };
  }> => {
    const response = await apiClient.post<{
      code: number;
      message: string;
      data: {
        media_id: string;
        draft_id: string;
        thumb_url: string;
        image_count: number;
        is_update: boolean;
      };
    }>('/articles/publish', data);
    return response.data;
  },
};