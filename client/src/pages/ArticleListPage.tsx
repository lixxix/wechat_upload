import { useEffect, useState, useMemo } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Plus, FileText, Clock, CheckCircle2 } from 'lucide-react';
import { useArticles } from '../hooks/useArticles';
import { articleApi } from '../api/article';
import { themeApi } from '../api/theme';
import { ArticleList } from '../components/article/ArticleList';
import { Button } from '../components/common/Button';
import { PageContainer } from '../components/layout/PageContainer';
import { Message, useMessage } from '../components/common/Message';
import type { Article } from '../types/article';

export function ArticleListPage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const offset = parseInt(searchParams.get('offset') || '0', 10);
  const limit = parseInt(searchParams.get('limit') || '10', 10);

  const { articles, isLoading, error, fetchArticles, deleteArticle } =
    useArticles();

  const { message: messageState, showMessage, hideMessage } = useMessage();
  const [publishingIds, setPublishingIds] = useState<Set<number>>(new Set());

  // Filter unpublished articles and sort by updated_at descending
  const filteredArticles = useMemo(() => {
    return articles
      .filter((article) => !article.public) // Only show unpublished (using public field)
      .sort((a, b) => new Date(b.updated_at).getTime() - new Date(a.updated_at).getTime());
  }, [articles]);

  useEffect(() => {
    fetchArticles(0, 100); // Fetch more articles client-side for filtering
  }, [fetchArticles]);

  // Re-fetch with pagination when page changes
  useEffect(() => {
    fetchArticles(offset, limit);
  }, [fetchArticles, offset, limit]);

  const handlePageChange = (newOffset: number, newLimit: number) => {
    navigate(`/articles?offset=${newOffset}&limit=${newLimit}`);
  };

  const handleEdit = (article: { id: number }) => {
    navigate(`/articles/${article.id}/edit`);
  };

  const handleDelete = async (article: { id: number }) => {
    await deleteArticle(article.id);
    fetchArticles(0, 100);
  };

  const handleClick = (article: { id: number }) => {
    navigate(`/articles/${article.id}`);
  };

  const handlePublish = async (article: Article) => {
    if (!article.title?.trim()) {
      showMessage('请先填写文章标题', 'error');
      return;
    }
    if (!article.content?.trim()) {
      showMessage('请先填写文章内容', 'error');
      return;
    }

    setPublishingIds((prev) => new Set([...prev, article.id]));
    try {
      // Get first available theme
      const themeResponse = await themeApi.getThemes();
      const themes = themeResponse.data?.themes || [];
      if (themes.length === 0) {
        showMessage('请先添加主题', 'error');
        return;
      }

      const response = await articleApi.publishArticle({
        article_id: article.id,
        theme_id: themes[0].theme_id,
      });

      if (response.code === 0) {
        showMessage(
          response.data.is_update
            ? `更新成功！已更新 ${response.data.image_count} 张图片到微信草稿箱`
            : `发布成功！已上传 ${response.data.image_count} 张图片到微信草稿箱`,
          'success'
        );
        // Refresh list to remove published article
        fetchArticles(0, 100);
      } else {
        showMessage('发布失败: ' + response.message, 'error');
      }
    } catch (err) {
      showMessage(err instanceof Error ? err.message : '发布失败', 'error');
    } finally {
      setPublishingIds((prev) => {
        const next = new Set(prev);
        next.delete(article.id);
        return next;
      });
    }
  };

  return (
    <PageContainer>
      <div className="space-y-6">
        {/* Header */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-semibold text-gray-900">文章管理</h1>
            <p className="text-sm text-gray-500 mt-1">
              共 {filteredArticles.length} 篇草稿文章
            </p>
          </div>
          <Button
            onClick={() => navigate('/articles/new')}
            leftIcon={<Plus className="w-4 h-4" />}
          >
            新建文章
          </Button>
        </div>

        {messageState && (
          <Message message={messageState} onClose={hideMessage} />
        )}

        {error && (
          <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-lg">
            {error}
          </div>
        )}

        {/* Stats Bar */}
        <div className="grid grid-cols-3 gap-4">
          <div className="bg-white rounded-xl border border-gray-100 p-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-amber-50 flex items-center justify-center">
                <FileText className="w-5 h-5 text-amber-500" />
              </div>
              <div>
                <p className="text-2xl font-semibold text-gray-900">{filteredArticles.length}</p>
                <p className="text-xs text-gray-500">草稿文章</p>
              </div>
            </div>
          </div>
          <div className="bg-white rounded-xl border border-gray-100 p-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-emerald-50 flex items-center justify-center">
                <CheckCircle2 className="w-5 h-5 text-emerald-500" />
              </div>
              <div>
                <p className="text-2xl font-semibold text-gray-900">
                  {articles.filter((a) => a.public).length}
                </p>
                <p className="text-xs text-gray-500">已发布</p>
              </div>
            </div>
          </div>
          <div className="bg-white rounded-xl border border-gray-100 p-4">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 rounded-lg bg-indigo-50 flex items-center justify-center">
                <Clock className="w-5 h-5 text-indigo-500" />
              </div>
              <div>
                <p className="text-2xl font-semibold text-gray-900">
                  {articles.length}
                </p>
                <p className="text-xs text-gray-500">全部文章</p>
              </div>
            </div>
          </div>
        </div>

        <ArticleList
          articles={filteredArticles}
          total={filteredArticles.length}
          offset={offset}
          limit={limit}
          isLoading={isLoading}
          onPageChange={handlePageChange}
          onEdit={handleEdit}
          onDelete={handleDelete}
          onClick={handleClick}
          onPublish={handlePublish}
          publishingIds={publishingIds}
        />
      </div>
    </PageContainer>
  );
}
