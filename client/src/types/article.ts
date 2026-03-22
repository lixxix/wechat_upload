export interface Article {
  id: number;
  created_at: string;
  updated_at: string;
  title: string;
  author: string;
  digest: string;
  content: string;
  content_source_url: string;
  thumb_media_id: string;
  show_cover_pic: number;
  url: string;
  thumb_url: string;
  public: boolean;
  user_id: number;
  draft_id?: string;
  published_at?: string;
}

export interface ArticleListResponse {
  articles: Article[];
  total: number;
  offset: number;
  limit: number;
}

export interface CreateArticleRequest {
  title: string;
  author: string;
  digest?: string;
  content: string;
  content_source_url?: string;
  thumb_media_id: string;
  show_cover_pic?: number;
  url?: string;
  thumb_url?: string;
  public?: boolean;
}

export interface UpdateArticleRequest extends Partial<CreateArticleRequest> {
  id: number;
}

export interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}