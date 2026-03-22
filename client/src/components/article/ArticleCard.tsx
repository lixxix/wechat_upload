import { useState } from 'react';
import { FileText, Clock, Send, Loader2, CheckCircle2, AlertCircle } from 'lucide-react';
import type { Article } from '../../types/article';

interface ArticleCardProps {
  article: Article;
  onClick?: () => void;
  onEdit?: () => void;
  onDelete?: () => void;
  onPublish?: (article: Article) => void;
  isPublishing?: boolean;
}

export function ArticleCard({
  article,
  onClick,
  onEdit,
  onDelete,
  onPublish,
  isPublishing = false,
}: ArticleCardProps) {
  const [isHovered, setIsHovered] = useState(false);

  const formatDate = (dateStr: string) => {
    const date = new Date(dateStr);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffHours = Math.floor(diffMs / (1000 * 60 * 60));
    const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24));

    if (diffHours < 1) return '刚刚';
    if (diffHours < 24) return `${diffHours}小时前`;
    if (diffDays < 7) return `${diffDays}天前`;
    return date.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' });
  };

  const hasBeenPublished = article.public;

  return (
    <div
      className={`group relative bg-white rounded-xl border transition-all duration-300 overflow-hidden ${
        isHovered
          ? 'border-indigo-200 shadow-lg shadow-indigo-100/50'
          : 'border-gray-100 shadow-sm'
      }`}
      onMouseEnter={() => setIsHovered(true)}
      onMouseLeave={() => setIsHovered(false)}
    >
      {/* Left accent bar */}
      <div
        className={`absolute left-0 top-0 bottom-0 w-1 transition-colors duration-300 ${
          hasBeenPublished ? 'bg-emerald-400' : 'bg-amber-400'
        }`}
      />

      <div className="flex items-stretch">
        {/* Thumbnail */}
        {article.thumb_url && (
          <div
            className="w-28 h-28 flex-shrink-0 cursor-pointer overflow-hidden"
            onClick={onClick}
          >
            <img
              src={article.thumb_url}
              alt={article.title}
              className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
            />
          </div>
        )}

        {/* Content */}
        <div className="flex-1 p-4 pl-5 min-w-0 flex flex-col justify-between">
          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0 flex-1 cursor-pointer" onClick={onClick}>
              <h3 className="text-base font-semibold text-gray-900 truncate group-hover:text-indigo-600 transition-colors">
                {article.title || '无标题文章'}
              </h3>
              <div className="flex items-center gap-3 mt-1.5 text-xs text-gray-400">
                <span className="inline-flex items-center gap-1">
                  <FileText className="w-3 h-3" />
                  {article.author || '未知作者'}
                </span>
                <span className="inline-flex items-center gap-1">
                  <Clock className="w-3 h-3" />
                  {formatDate(article.updated_at)}
                </span>
              </div>
            </div>

            {/* Status Badge */}
            <div className="flex-shrink-0">
              {hasBeenPublished ? (
                <span className="inline-flex items-center gap-1.5 px-2.5 py-1 text-xs font-medium rounded-full bg-emerald-50 text-emerald-600 border border-emerald-100">
                  <CheckCircle2 className="w-3.5 h-3.5" />
                  已发布
                </span>
              ) : (
                <span className="inline-flex items-center gap-1.5 px-2.5 py-1 text-xs font-medium rounded-full bg-amber-50 text-amber-600 border border-amber-100">
                  <AlertCircle className="w-3.5 h-3.5" />
                  草稿
                </span>
              )}
            </div>
          </div>

          {/* Digest */}
          {article.digest && (
            <p className="text-sm text-gray-500 mt-2 line-clamp-1">{article.digest}</p>
          )}

          {/* Actions */}
          <div className="flex items-center justify-between mt-3 pt-3 border-t border-gray-50">
            <div className="flex items-center gap-1">
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  onEdit?.();
                }}
                className="px-3 py-1.5 text-xs font-medium text-gray-600 hover:text-indigo-600 hover:bg-indigo-50 rounded-md transition-colors"
              >
                编辑
              </button>
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  onDelete?.();
                }}
                className="px-3 py-1.5 text-xs font-medium text-gray-600 hover:text-red-600 hover:bg-red-50 rounded-md transition-colors"
              >
                删除
              </button>
            </div>

            {/* Publish Button - only for unpublished */}
            {!hasBeenPublished && onPublish && (
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  onPublish(article);
                }}
                disabled={isPublishing}
                className="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-md bg-indigo-600 text-white hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                {isPublishing ? (
                  <>
                    <Loader2 className="w-3.5 h-3.5 animate-spin" />
                    发布中...
                  </>
                ) : (
                  <>
                    <Send className="w-3.5 h-3.5" />
                    发布
                  </>
                )}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
