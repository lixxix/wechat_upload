import { useState, useEffect, useCallback, useRef } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Image, Music, Video, FileText, Trash2, ChevronLeft, ChevronRight, RefreshCw } from 'lucide-react';
import { materialApi, type MaterialType, type MaterialItem } from '../api/material';
import { Button } from '../components/common/Button';
import { PageContainer } from '../components/layout/PageContainer';
import { Message, useMessage } from '../components/common/Message';

const MATERIAL_TYPES: { type: MaterialType; label: string; icon: typeof Image }[] = [
  { type: 'image', label: '图片', icon: Image },
  { type: 'voice', label: '语音', icon: Music },
  { type: 'video', label: '视频', icon: Video },
  { type: 'thumb', label: '缩略图', icon: FileText },
];

export function MaterialPage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const { message, showMessage } = useMessage();
  const showMessageRef = useRef(showMessage);
  showMessageRef.current = showMessage;

  const [activeType, setActiveType] = useState<MaterialType>(
    (searchParams.get('type') as MaterialType) || 'image'
  );
  const [materials, setMaterials] = useState<MaterialItem[]>([]);
  const [totalCount, setTotalCount] = useState(0);
  const [isLoading, setIsLoading] = useState(false);
  const [offset, setOffset] = useState(parseInt(searchParams.get('offset') || '0', 10));
  const [deleteId, setDeleteId] = useState<string | null>(null);

  const limit = 20;

  const fetchMaterials = useCallback(async () => {
    setIsLoading(true);
    try {
      const response = await materialApi.listMaterials(activeType, offset, limit);
      if (response.code === 0) {
        setMaterials(response.data.item || []);
        setTotalCount(response.data.total_count || 0);
      } else {
        showMessageRef.current('获取素材列表失败: ' + response.message, 'error');
      }
    } catch (err) {
      showMessageRef.current(err instanceof Error ? err.message : '获取素材列表失败', 'error');
    } finally {
      setIsLoading(false);
    }
  }, [activeType, offset]);

  useEffect(() => {
    fetchMaterials();
  }, [fetchMaterials]);

  const handleTypeChange = (type: MaterialType) => {
    setActiveType(type);
    setOffset(0);
    setSearchParams({ type, offset: '0' });
  };

  const handlePageChange = (newOffset: number) => {
    setOffset(newOffset);
    setSearchParams({ type: activeType, offset: String(newOffset) });
  };

  const handleDelete = async (mediaId: string) => {
    if (!confirm('确定要删除这个素材吗？')) return;

    setDeleteId(mediaId);
    try {
      const response = await materialApi.deleteMaterial(mediaId);
      if (response.code === 0) {
        showMessage('删除成功', 'success');
        fetchMaterials();
      } else {
        showMessage('删除失败: ' + response.message, 'error');
      }
    } catch (err) {
      showMessage(err instanceof Error ? err.message : '删除失败', 'error');
    } finally {
      setDeleteId(null);
    }
  };

  const formatDate = (timestamp: number) => {
    return new Date(timestamp * 1000).toLocaleString('zh-CN');
  };

  return (
    <PageContainer>
      <div className="space-y-6">
        {/* Header */}
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Button variant="secondary" size="sm" onClick={() => navigate('/dashboard')}>
              返回
            </Button>
            <div>
              <h1 className="text-2xl font-semibold text-gray-900">素材管理</h1>
              <p className="text-sm text-gray-500 mt-1">
                共 {totalCount} 个素材
              </p>
            </div>
          </div>
          <div className="flex gap-3">
            <Button
              variant="secondary"
              leftIcon={<RefreshCw className="w-4 h-4" />}
              onClick={fetchMaterials}
              disabled={isLoading}
            >
              刷新
            </Button>
          </div>
        </div>

        <Message message={message} />

        {/* Type Tabs */}
        <div className="bg-white rounded-xl shadow-sm p-1 flex gap-1">
          {MATERIAL_TYPES.map(({ type, label, icon: Icon }) => (
            <button
              key={type}
              onClick={() => handleTypeChange(type)}
              className={`flex items-center gap-2 px-4 py-2 rounded-lg text-sm font-medium transition-all ${
                activeType === type
                  ? 'bg-gradient-to-r from-[#667eea] to-[#764ba2] text-white shadow-md'
                  : 'text-gray-600 hover:bg-gray-100'
              }`}
            >
              <Icon className="w-4 h-4" />
              {label}
            </button>
          ))}
        </div>

        {/* Material List */}
        <div className="bg-white rounded-xl shadow-sm overflow-hidden">
          {isLoading ? (
            <div className="flex items-center justify-center py-20">
              <div className="animate-spin w-8 h-8 border-4 border-purple-500 border-t-transparent rounded-full" />
            </div>
          ) : materials.length === 0 ? (
            <div className="text-center py-20 text-gray-400">
              <p>暂无素材</p>
            </div>
          ) : (
            <>
              <table className="w-full">
                <thead className="bg-gray-50 border-b border-gray-100">
                  <tr>
                    <th className="text-left px-4 py-3 text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {activeType === 'image' || activeType === 'thumb' ? '预览' : '名称'}
                    </th>
                    <th className="text-left px-4 py-3 text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Media ID
                    </th>
                    <th className="text-left px-4 py-3 text-xs font-medium text-gray-500 uppercase tracking-wider">
                      更新时间
                    </th>
                    <th className="text-right px-4 py-3 text-xs font-medium text-gray-500 uppercase tracking-wider">
                      操作
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-100">
                  {materials.map((item) => (
                    <tr key={item.media_id} className="hover:bg-gray-50">
                      <td className="px-4 py-3">
                        {activeType === 'image' || activeType === 'thumb' ? (
                          item.url ? (
                            <img
                              src={item.url}
                              alt=""
                              className="w-16 h-16 object-cover rounded-lg"
                            />
                          ) : (
                            <div className="w-16 h-16 bg-gray-100 rounded-lg flex items-center justify-center">
                              <Image className="w-6 h-6 text-gray-400" />
                            </div>
                          )
                        ) : activeType === 'video' ? (
                          <div className="flex items-center gap-2">
                            <Video className="w-8 h-8 text-blue-500" />
                            <span className="text-sm text-gray-600">{item.name || '视频'}</span>
                          </div>
                        ) : activeType === 'voice' ? (
                          <div className="flex items-center gap-2">
                            <Music className="w-8 h-8 text-green-500" />
                            <span className="text-sm text-gray-600">{item.name || '语音'}</span>
                          </div>
                        ) : null}
                      </td>
                      <td className="px-4 py-3">
                        <span className="text-xs text-gray-500 font-mono break-all">
                          {item.media_id}
                        </span>
                      </td>
                      <td className="px-4 py-3">
                        <span className="text-sm text-gray-600">
                          {formatDate(item.update_time)}
                        </span>
                      </td>
                      <td className="px-4 py-3 text-right">
                        <Button
                          variant="danger"
                          size="sm"
                          leftIcon={<Trash2 className="w-4 h-4" />}
                          onClick={() => handleDelete(item.media_id)}
                          isLoading={deleteId === item.media_id}
                        >
                          删除
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>

              {/* Pagination */}
              {totalCount > limit && (
                <div className="flex items-center justify-between px-4 py-3 bg-gray-50 border-t border-gray-100">
                  <span className="text-sm text-gray-500">
                    显示 {offset + 1}-{Math.min(offset + limit, totalCount)}，共 {totalCount}
                  </span>
                  <div className="flex gap-2">
                    <Button
                      variant="secondary"
                      size="sm"
                      leftIcon={<ChevronLeft className="w-4 h-4" />}
                      onClick={() => handlePageChange(Math.max(0, offset - limit))}
                      disabled={offset === 0}
                    >
                      上一页
                    </Button>
                    <Button
                      variant="secondary"
                      size="sm"
                      rightIcon={<ChevronRight className="w-4 h-4" />}
                      onClick={() => handlePageChange(offset + limit)}
                      disabled={offset + limit >= totalCount}
                    >
                      下一页
                    </Button>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    </PageContainer>
  );
}