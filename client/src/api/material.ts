import { apiClient } from './client';

export type MaterialType = 'image' | 'voice' | 'video' | 'thumb';

export interface MaterialItem {
  media_id: string;
  name?: string;
  update_time: number;
  url?: string;
  content?: {
    news_item?: NewsItem[];
  };
}

export interface NewsItem {
  title: string;
  author: string;
  digest: string;
  content: string;
  content_source_url: string;
  thumb_media_id: string;
  show_cover_pic: number;
  need_open_comment: number;
  only_fans_can_comment: number;
  url?: string;
  thumb_url?: string;
}

export interface ListMaterialsResponse {
  total_count: number;
  item_count: number;
  item: MaterialItem[];
}

export interface AddMaterialResponse {
  media_id: string;
  url?: string;
  errcode: number;
  errmsg: string;
}

export const materialApi = {
  // 批量获取永久素材列表
  listMaterials: async (
    type: MaterialType,
    offset: number = 0,
    count: number = 20
  ): Promise<{ code: number; message: string; data: ListMaterialsResponse }> => {
    const response = await apiClient.post<{ code: number; message: string; data: ListMaterialsResponse }>(
      '/material/list',
      { type, offset, count }
    );
    return response.data;
  },

  // 获取永久素材
  getMaterial: async (
    mediaId: string
  ): Promise<{ code: number; message: string; data: MaterialItem }> => {
    const response = await apiClient.post<{ code: number; message: string; data: MaterialItem }>(
      '/material/get',
      { media_id: mediaId }
    );
    return response.data;
  },

  // 删除永久素材
  deleteMaterial: async (
    mediaId: string
  ): Promise<{ code: number; message: string }> => {
    const response = await apiClient.post<{ code: number; message: string }>(
      '/material/delete',
      { media_id: mediaId }
    );
    return response.data;
  },

  // 上传永久素材
  uploadMaterial: async (
    file: File,
    type: MaterialType,
    title?: string,
    introduction?: string
  ): Promise<{ code: number; message: string; data: AddMaterialResponse }> => {
    const formData = new FormData();
    formData.append('type', type);
    formData.append('media', file);
    if (title) formData.append('title', title);
    if (introduction) formData.append('introduction', introduction);

    const response = await apiClient.post<{ code: number; message: string; data: AddMaterialResponse }>(
      '/material/upload',
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      }
    );
    return response.data;
  },
};