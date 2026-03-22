import { useState, useRef } from 'react';
import { Image, Link, Upload, Loader2 } from 'lucide-react';
import { imageApi } from '../../api/image';

interface CoverImagePickerProps {
  value: string;
  onChange: (value: string) => void;
  onMediaIdChange?: (mediaId: string) => void;
}

export function CoverImagePicker({ value, onChange, onMediaIdChange }: CoverImagePickerProps) {
  const [inputValue, setInputValue] = useState(value);
  const [isUploading, setIsUploading] = useState(false);
  const [uploadProgress, setUploadProgress] = useState('');
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleBlur = () => {
    onChange(inputValue);
  };

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setIsUploading(true);
    setUploadProgress('正在上传到微信...');

    try {
      const response = await imageApi.uploadLocalImage(file, 'thumb');

      if (response.code === 0) {
        // 上传成功，更新 thumb_url 和 thumb_media_id
        onChange(response.data.url);
        onMediaIdChange?.(response.data.media_id);
        setInputValue(response.data.url);
        setUploadProgress('上传成功');
      } else {
        setUploadProgress('上传失败: ' + response.message);
      }
    } catch (err) {
      setUploadProgress('上传失败');
      console.error('上传封面图失败:', err);
    } finally {
      setIsUploading(false);
      // 清空文件输入，允许重新选择同一文件
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    }
  };

  const triggerFileUpload = () => {
    fileInputRef.current?.click();
  };

  return (
    <div className="space-y-2">
      <label className="block text-sm font-medium text-gray-700">封面图片</label>
      <div className="flex gap-4">
        <div className="flex-1">
          <div className="relative">
            <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <Link className="h-4 w-4 text-gray-400" />
            </div>
            <input
              type="text"
              value={inputValue}
              onChange={(e) => setInputValue(e.target.value)}
              onBlur={handleBlur}
              placeholder="输入封面图片 URL"
              className="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md text-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500"
            />
          </div>
        </div>

        {/* 上传按钮 */}
        <button
          type="button"
          onClick={triggerFileUpload}
          disabled={isUploading}
          className="flex items-center gap-2 px-4 py-2 bg-indigo-600 text-white rounded-md hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {isUploading ? (
            <>
              <Loader2 className="w-4 h-4 animate-spin" />
              <span className="text-sm">上传中</span>
            </>
          ) : (
            <>
              <Upload className="w-4 h-4" />
              <span className="text-sm">上传</span>
            </>
          )}
        </button>

        <input
          ref={fileInputRef}
          type="file"
          accept="image/*"
          onChange={handleFileChange}
          className="hidden"
        />

        {value && (
          <div className="w-24 h-12 flex-shrink-0">
            <img
              src={value}
              alt="封面预览"
              className="w-full h-full object-cover rounded border border-gray-200"
              onError={(e) => {
                (e.target as HTMLImageElement).src = '';
              }}
            />
          </div>
        )}
      </div>

      {/* 上传进度/状态 */}
      {isUploading && (
        <div className="text-sm text-indigo-600">{uploadProgress}</div>
      )}

      {!value && (
        <div className="w-full h-32 border-2 border-dashed border-gray-300 rounded-lg flex items-center justify-center text-gray-400">
          <div className="text-center">
            <Image className="w-8 h-8 mx-auto" />
            <p className="text-xs mt-1">输入 URL 或上传图片</p>
          </div>
        </div>
      )}
    </div>
  );
}
