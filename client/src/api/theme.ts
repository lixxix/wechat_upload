import { apiClient } from './client';
import type { ThemeListResponse } from '../types/theme';
import type { ApiResponse } from '../types/article';

export const themeApi = {
  getThemes: async (): Promise<ApiResponse<ThemeListResponse>> => {
    const response = await apiClient.get<ApiResponse<ThemeListResponse>>(
      '/themes'
    );
    return response.data;
  },
};

export interface PreviewArticleRequest {
  article_id: number;
  theme_id: number;
}

export interface PreviewArticleResponse {
  html_content: string;
  article_title: string;
  theme_name: string;
}

export const previewApi = {
  previewArticle: async (
    data: PreviewArticleRequest
  ): Promise<ApiResponse<PreviewArticleResponse>> => {
    const response = await apiClient.post<ApiResponse<PreviewArticleResponse>>(
      '/articles/preview',
      data
    );
    return response.data;
  },
};
