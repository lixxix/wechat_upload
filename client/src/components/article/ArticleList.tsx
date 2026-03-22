import { useState } from 'react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { ArticleCard } from './ArticleCard';
import { ConfirmDialog } from './ConfirmDialog';
import type { Article } from '../../types/article';

interface ArticleListProps {
  articles: Article[];
  total: number;
  offset: number;
  limit: number;
  isLoading?: boolean;
  onPageChange: (offset: number, limit: number) => void;
  onEdit?: (article: Article) => void;
  onDelete?: (article: Article) => void;
  onClick?: (article: Article) => void;
  onPublish?: (article: Article) => void;
  publishingIds?: Set<number>;
}

export function ArticleList({
  articles,
  total,
  offset,
  limit,
  isLoading = false,
  onPageChange,
  onEdit,
  onDelete,
  onClick,
  onPublish,
  publishingIds = new Set(),
}: ArticleListProps) {
  const [deleteTarget, setDeleteTarget] = useState<Article | null>(null);
  const totalPages = Math.ceil(total / limit);
  const currentPage = Math.floor(offset / limit) + 1;

  const handlePrevPage = () => {
    if (offset > 0) {
      onPageChange(Math.max(0, offset - limit), limit);
    }
  };

  const handleNextPage = () => {
    if (offset + limit < total) {
      onPageChange(offset + limit, limit);
    }
  };

  const handlePageClick = (page: number) => {
    onPageChange((page - 1) * limit, limit);
  };

  const pageNumbers: number[] = [];
  const maxVisible = 5;
  let start = Math.max(1, currentPage - Math.floor(maxVisible / 2));
  let end = Math.min(totalPages, start + maxVisible - 1);
  if (end - start < maxVisible - 1) {
    start = Math.max(1, end - maxVisible + 1);
  }
  for (let i = start; i <= end; i++) {
    pageNumbers.push(i);
  }

  const handleDeleteConfirm = () => {
    if (deleteTarget && onDelete) {
      onDelete(deleteTarget);
    }
    setDeleteTarget(null);
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-12">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600" />
      </div>
    );
  }

  if (articles.length === 0) {
    return (
      <div className="text-center py-12">
        <p className="text-gray-500">暂无文章</p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="space-y-3">
        {articles.map((article) => (
          <ArticleCard
            key={article.id}
            article={article}
            onClick={() => onClick?.(article)}
            onEdit={() => onEdit?.(article)}
            onDelete={() => setDeleteTarget(article)}
            onPublish={onPublish ? () => onPublish(article) : undefined}
            isPublishing={publishingIds.has(article.id)}
          />
        ))}
      </div>

      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-2 mt-6">
          <button
            onClick={handlePrevPage}
            disabled={offset === 0}
            className="p-2 rounded hover:bg-gray-100 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ChevronLeft className="w-5 h-5" />
          </button>

          {start > 1 && (
            <>
              <button
                onClick={() => handlePageClick(1)}
                className="px-3 py-1 text-sm rounded hover:bg-gray-100"
              >
                1
              </button>
              {start > 2 && <span className="text-gray-400">...</span>}
            </>
          )}

          {pageNumbers.map((page) => (
            <button
              key={page}
              onClick={() => handlePageClick(page)}
              className={`px-3 py-1 text-sm rounded ${
                page === currentPage
                  ? 'bg-indigo-600 text-white'
                  : 'hover:bg-gray-100'
              }`}
            >
              {page}
            </button>
          ))}

          {end < totalPages && (
            <>
              {end < totalPages - 1 && <span className="text-gray-400">...</span>}
              <button
                onClick={() => handlePageClick(totalPages)}
                className="px-3 py-1 text-sm rounded hover:bg-gray-100"
              >
                {totalPages}
              </button>
            </>
          )}

          <button
            onClick={handleNextPage}
            disabled={offset + limit >= total}
            className="p-2 rounded hover:bg-gray-100 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <ChevronRight className="w-5 h-5" />
          </button>
        </div>
      )}

      <ConfirmDialog
        isOpen={deleteTarget !== null}
        title="确认删除"
        message={`确定要删除文章 "${deleteTarget?.title}" 吗？此操作不可撤销。`}
        confirmText="删除"
        onConfirm={handleDeleteConfirm}
        onCancel={() => setDeleteTarget(null)}
      />
    </div>
  );
}