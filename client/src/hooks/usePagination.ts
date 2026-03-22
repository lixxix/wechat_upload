import { useCallback, useMemo } from 'react';

interface UsePaginationOptions {
  total: number;
  limit: number;
  offset: number;
}

interface UsePaginationReturn {
  totalPages: number;
  currentPage: number;
  hasNextPage: boolean;
  hasPrevPage: boolean;
  nextPage: () => void;
  prevPage: () => void;
  goToPage: (page: number) => void;
  pageNumbers: number[];
}

export function usePagination({
  total,
  limit,
  offset,
}: UsePaginationOptions): UsePaginationReturn {
  const totalPages = Math.ceil(total / limit);
  const currentPage = Math.floor(offset / limit) + 1;

  const hasNextPage = offset + limit < total;
  const hasPrevPage = offset > 0;

  const nextPage = useCallback(() => {
    if (hasNextPage) {
      window.location.href = `?offset=${offset + limit}&limit=${limit}`;
    }
  }, [hasNextPage, offset, limit]);

  const prevPage = useCallback(() => {
    if (hasPrevPage) {
      window.location.href = `?offset=${Math.max(0, offset - limit)}&limit=${limit}`;
    }
  }, [hasPrevPage, offset, limit]);

  const goToPage = useCallback(
    (page: number) => {
      const newOffset = (page - 1) * limit;
      window.location.href = `?offset=${newOffset}&limit=${limit}`;
    },
    [limit]
  );

  const pageNumbers = useMemo(() => {
    const pages: number[] = [];
    const maxVisible = 5;
    let start = Math.max(1, currentPage - Math.floor(maxVisible / 2));
    let end = Math.min(totalPages, start + maxVisible - 1);

    if (end - start < maxVisible - 1) {
      start = Math.max(1, end - maxVisible + 1);
    }

    for (let i = start; i <= end; i++) {
      pages.push(i);
    }
    return pages;
  }, [currentPage, totalPages]);

  return {
    totalPages,
    currentPage,
    hasNextPage,
    hasPrevPage,
    nextPage,
    prevPage,
    goToPage,
    pageNumbers,
  };
}