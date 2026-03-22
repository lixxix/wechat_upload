export interface Theme {
  id: number;
  theme_id: number;
  name: string;
  description: string;
  cover: string;
  author_name: string;
}

export interface ThemeListResponse {
  themes: Theme[];
}
