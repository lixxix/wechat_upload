import { ArrowLeft, Calendar, Edit2, Globe, Lock, Trash2, User } from 'lucide-react';
import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { ArticlePreview } from '../components/article/ArticlePreview';
import { ConfirmDialog } from '../components/article/ConfirmDialog';
import { Button } from '../components/common/Button';
import { PageContainer } from '../components/layout/PageContainer';
import { useArticles } from '../hooks/useArticles';

export function ArticleDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { selectedArticle, fetchArticle, deleteArticle, isLoading } = useArticles();
  const [showDeleteDialog, setShowDeleteDialog] = useState(false);
  const [isDeleting, setIsDeleting] = useState(false);

  useEffect(() => {
    if (id) {
      fetchArticle(parseInt(id, 10));
    }
  }, [id, fetchArticle]);

  const handleDelete = async () => {
    if (!id) return;
    setIsDeleting(true);
    try {
      await deleteArticle(parseInt(id, 10));
      navigate('/articles');
    } catch {
      setIsDeleting(false);
      setShowDeleteDialog(false);
    }
  };

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  if (isLoading || !selectedArticle) {
    return (
      <PageContainer>
        <div className="flex items-center justify-center py-12">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
        </div>
      </PageContainer>
    );
  }

  return (
    <PageContainer>
      <div className="max-w-4xl mx-auto space-y-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Button
              variant="secondary"
              onClick={() => navigate('/articles')}
              leftIcon={<ArrowLeft className="w-4 h-4" />}
            >
              返回列表
            </Button>
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="secondary"
              onClick={() => navigate(`/articles/${id}/edit`)}
              leftIcon={<Edit2 className="w-4 h-4" />}
            >
              编辑
            </Button>
            <Button
              variant="danger"
              onClick={() => setShowDeleteDialog(true)}
              leftIcon={<Trash2 className="w-4 h-4" />}
            >
              删除
            </Button>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow overflow-hidden">
          {selectedArticle.thumb_url && (
            <div className="w-full h-64">
              <img
                src={selectedArticle.thumb_url}
                alt={selectedArticle.title}
                className="w-full h-full object-cover"
              />
            </div>
          )}

          <div className="p-6 space-y-6">
            <div>
              <h1 className="text-2xl font-semibold text-gray-900">
                {selectedArticle.title}
              </h1>
              <div className="flex items-center gap-4 mt-3 text-sm text-gray-500">
                <span className="inline-flex items-center gap-1">
                  <User className="w-4 h-4" />
                  {selectedArticle.author}
                </span>
                <span className="inline-flex items-center gap-1">
                  <Calendar className="w-4 h-4" />
                  {formatDate(selectedArticle.updated_at)}
                </span>
                {selectedArticle.public ? (
                  <span className="inline-flex items-center gap-1 px-2 py-1 rounded-full bg-green-100 text-green-700">
                    <Globe className="w-3 h-3" />
                    已发布
                  </span>
                ) : (
                  <span className="inline-flex items-center gap-1 px-2 py-1 rounded-full bg-gray-100 text-gray-600">
                    <Lock className="w-3 h-3" />
                    草稿
                  </span>
                )}
              </div>
            </div>

            {selectedArticle.digest && (
              <div className="border-l-4 border-indigo-200 pl-4 py-1 bg-gray-50">
                <p className="text-gray-600">{selectedArticle.digest}</p>
              </div>
            )}

            {selectedArticle.content_source_url && (
              <div className="text-sm">
                <span className="text-gray-500">原文链接：</span>
                <a
                  href={selectedArticle.content_source_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-indigo-600 hover:underline"
                >
                  {selectedArticle.content_source_url}
                </a>
              </div> 
            )}

            <div className="border-t pt-6">
              <ArticlePreview  content={selectedArticle.content} />
            </div>
          </div>
        </div>

        <ConfirmDialog
          isOpen={showDeleteDialog}
          title="确认删除"
          message={`确定要删除文章 "${selectedArticle.title}" 吗？此操作不可撤销。`}
          confirmText="删除"
          onConfirm={handleDelete}
          onCancel={() => setShowDeleteDialog(false)}
          isLoading={isDeleting}
        />
      </div>
    </PageContainer>
  );
}