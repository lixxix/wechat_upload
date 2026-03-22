import { apiClient } from './client';

export interface UploadImageResponse {
  media_id: string;
  url: string;
  cached: boolean;
}

export interface ListImagesResponse {
  images: UploadedImage[];
  total: number;
  offset: number;
  limit: number;
}

export interface UploadedImage {
  id: number;
  original_url: string;
  wechat_url: string;
  media_id: string;
  filename: string;
  file_size: number;
  material_type: string;
  created_at: string;
}

export const imageApi = {
  // 上传图片URL到微信（带检查，已上传过则直接返回）
  uploadImageWithCheck: async (
    imageUrl: string,
    type: 'image' | 'thumb' = 'image'
  ): Promise<{ code: number; message: string; data: UploadImageResponse }> => {
    const response = await apiClient.post<{ code: number; message: string; data: UploadImageResponse }>(
      '/images/upload',
      { image_url: imageUrl, type }
    );
    return response.data;
  },

  // 上传本地图片到微信
  uploadLocalImage: async (
    file: File,
    type: 'image' | 'thumb' = 'image'
  ): Promise<{ code: number; message: string; data: UploadImageResponse }> => {
    const formData = new FormData();
    formData.append('media', file);
    formData.append('type', type);

    const response = await apiClient.post<{ code: number; message: string; data: UploadImageResponse }>(
      '/images/upload-local',
      formData,
      {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      }
    );
    return response.data;
  },

  // 获取图片列表
  listImages: async (
    offset: number = 0,
    limit: number = 20
  ): Promise<{ code: number; message: string; data: ListImagesResponse }> => {
    const response = await apiClient.get<{ code: number; message: string; data: ListImagesResponse }>(
      `/images?offset=${offset}&limit=${limit}`
    );
    return response.data;
  },
};
