export interface User {
  id: number;
  username: string;
  wechat_config?: WechatConfig;
}

export interface WechatConfig {
  app_id: string;
  app_secret: string;
  api_url: string;
  nickname?: string;
  is_active: boolean;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  password: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}
