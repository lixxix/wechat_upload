import {
  createContext,
  useCallback,
  useContext,
  useReducer,
  type ReactNode,
} from 'react';
import type {
  Article,
  ArticleListResponse,
  CreateArticleRequest,
  UpdateArticleRequest,
} from '../types/article';
import { articleApi } from '../api/article';

interface ArticleState {
  articles: Article[];
  selectedArticle: Article | null;
  total: number;
  offset: number;
  limit: number;
  isLoading: boolean;
  error: string | null;
}

type ArticleAction =
  | { type: 'SET_LOADING'; payload: boolean }
  | { type: 'SET_ERROR'; payload: string | null }
  | { type: 'SET_ARTICLES'; payload: ArticleListResponse }
  | { type: 'SET_SELECTED_ARTICLE'; payload: Article | null }
  | { type: 'ADD_ARTICLE'; payload: Article }
  | { type: 'UPDATE_ARTICLE'; payload: Article }
  | { type: 'DELETE_ARTICLE'; payload: number };

interface ArticleContextType extends ArticleState {
  fetchArticles: (offset?: number, limit?: number) => Promise<void>;
  fetchArticle: (id: number) => Promise<void>;
  createArticle: (data: CreateArticleRequest) => Promise<Article>;
  updateArticle: (data: UpdateArticleRequest) => Promise<Article>;
  deleteArticle: (id: number) => Promise<void>;
  clearSelectedArticle: () => void;
  clearError: () => void;
}

const initialState: ArticleState = {
  articles: [],
  selectedArticle: null,
  total: 0,
  offset: 0,
  limit: 10,
  isLoading: false,
  error: null,
};

function articleReducer(
  state: ArticleState,
  action: ArticleAction
): ArticleState {
  switch (action.type) {
    case 'SET_LOADING':
      return { ...state, isLoading: action.payload, error: null };
    case 'SET_ERROR':
      return { ...state, error: action.payload, isLoading: false };
    case 'SET_ARTICLES':
      return {
        ...state,
        articles: action.payload.articles,
        total: action.payload.total,
        offset: action.payload.offset,
        limit: action.payload.limit,
        isLoading: false,
        error: null,
      };
    case 'SET_SELECTED_ARTICLE':
      return { ...state, selectedArticle: action.payload, isLoading: false };
    case 'ADD_ARTICLE':
      return {
        ...state,
        articles: [action.payload, ...state.articles],
        total: state.total + 1,
        isLoading: false,
      };
    case 'UPDATE_ARTICLE':
      return {
        ...state,
        articles: state.articles.map((a) =>
          a.id === action.payload.id ? action.payload : a
        ),
        selectedArticle:
          state.selectedArticle?.id === action.payload.id
            ? action.payload
            : state.selectedArticle,
        isLoading: false,
      };
    case 'DELETE_ARTICLE':
      return {
        ...state,
        articles: state.articles.filter((a) => a.id !== action.payload),
        total: Math.max(0, state.total - 1),
        selectedArticle:
          state.selectedArticle?.id === action.payload
            ? null
            : state.selectedArticle,
        isLoading: false,
      };
    default:
      return state;
  }
}

const ArticleContext = createContext<ArticleContextType | undefined>(
  undefined
);

export function ArticleProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(articleReducer, initialState);

  const fetchArticles = useCallback(
    async (offset = 0, limit = 10) => {
      dispatch({ type: 'SET_LOADING', payload: true });
      try {
        const response = await articleApi.getArticles(offset, limit);
        if (response.code === 0) {
          dispatch({ type: 'SET_ARTICLES', payload: response.data });
        } else {
          dispatch({ type: 'SET_ERROR', payload: response.message });
        }
      } catch (err) {
        dispatch({ type: 'SET_ERROR', payload: '获取文章列表失败' });
      }
    },
    []
  );

  const fetchArticle = useCallback(async (id: number) => {
    dispatch({ type: 'SET_LOADING', payload: true });
    try {
      const response = await articleApi.getArticle(id);
      if (response.code === 0) {
        dispatch({ type: 'SET_SELECTED_ARTICLE', payload: response.data });
      } else {
        dispatch({ type: 'SET_ERROR', payload: response.message });
      }
    } catch {
      dispatch({ type: 'SET_ERROR', payload: '获取文章详情失败' });
    }
  }, []);

  const createArticle = useCallback(
    async (data: CreateArticleRequest): Promise<Article> => {
      dispatch({ type: 'SET_LOADING', payload: true });
      const response = await articleApi.createArticle(data);
      if (response.code === 0) {
        dispatch({ type: 'ADD_ARTICLE', payload: response.data });
        return response.data;
      }
      dispatch({ type: 'SET_ERROR', payload: response.message });
      throw new Error(response.message);
    },
    []
  );

  const updateArticle = useCallback(
    async (data: UpdateArticleRequest): Promise<Article> => {
      dispatch({ type: 'SET_LOADING', payload: true });
      const response = await articleApi.updateArticle(data);
      if (response.code === 0) {
        dispatch({ type: 'UPDATE_ARTICLE', payload: response.data });
        return response.data;
      }
      dispatch({ type: 'SET_ERROR', payload: response.message });
      throw new Error(response.message);
    },
    []
  );

  const deleteArticle = useCallback(async (id: number) => {
    dispatch({ type: 'SET_LOADING', payload: true });
    const response = await articleApi.deleteArticle(id);
    if (response.code === 0) {
      dispatch({ type: 'DELETE_ARTICLE', payload: id });
    } else {
      dispatch({ type: 'SET_ERROR', payload: response.message });
      throw new Error(response.message);
    }
  }, []);

  const clearSelectedArticle = useCallback(() => {
    dispatch({ type: 'SET_SELECTED_ARTICLE', payload: null });
  }, []);

  const clearError = useCallback(() => {
    dispatch({ type: 'SET_ERROR', payload: null });
  }, []);

  return (
    <ArticleContext.Provider
      value={{
        ...state,
        fetchArticles,
        fetchArticle,
        createArticle,
        updateArticle,
        deleteArticle,
        clearSelectedArticle,
        clearError,
      }}
    >
      {children}
    </ArticleContext.Provider>
  );
}

export function useArticle(): ArticleContextType {
  const context = useContext(ArticleContext);
  if (!context) {
    throw new Error('useArticle must be used within an ArticleProvider');
  }
  return context;
}