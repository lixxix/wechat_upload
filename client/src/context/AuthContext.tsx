import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useReducer,
  type ReactNode,
} from 'react';
import type { User, WechatConfig } from '../types/auth';
import { authApi } from '../api/auth';
import { storage } from '../utils/storage';

interface AuthState {
  user: User | null;
  token: string | null;
  isAuthenticated: boolean;
  isLoading: boolean;
}

type AuthAction =
  | { type: 'SET_LOADING'; payload: boolean }
  | { type: 'SET_AUTH'; payload: { user: User; token: string } }
  | { type: 'LOGOUT' }
  | { type: 'UPDATE_USER'; payload: User };

interface AuthContextType extends AuthState {
  login: (username: string, password: string) => Promise<void>;
  register: (username: string, password: string) => Promise<void>;
  logout: () => void;
  updateWechatConfig: (config: WechatConfig) => Promise<void>;
}

const initialState: AuthState = {
  user: null,
  token: storage.getToken(),
  isAuthenticated: false,
  isLoading: true,
};

function authReducer(state: AuthState, action: AuthAction): AuthState {
  switch (action.type) {
    case 'SET_LOADING':
      return { ...state, isLoading: action.payload };
    case 'SET_AUTH':
      return {
        ...state,
        user: action.payload.user,
        token: action.payload.token,
        isAuthenticated: true,
        isLoading: false,
      };
    case 'LOGOUT':
      return {
        ...state,
        user: null,
        token: null,
        isAuthenticated: false,
        isLoading: false,
      };
    case 'UPDATE_USER':
      return { ...state, user: action.payload };
    default:
      return state;
  }
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(authReducer, initialState);

  useEffect(() => {
    const checkAuth = async () => {
      const token = storage.getToken();
      if (!token) {
        dispatch({ type: 'SET_LOADING', payload: false });
        return;
      }

      try {
        const response = await authApi.getMe();
        if (response.code === 0) {
          dispatch({
            type: 'SET_AUTH',
            payload: { user: response.data, token },
          });
        } else {
          storage.clear();
          dispatch({ type: 'LOGOUT' });
        }
      } catch {
        storage.clear();
        dispatch({ type: 'LOGOUT' });
      }
    };

    checkAuth();
  }, []);

  const login = useCallback(async (username: string, password: string) => {
    const response = await authApi.login({ username, password });
    if (response.code === 0) {
      storage.setToken(response.data.token);
      storage.setUser(JSON.stringify(response.data.user));
      dispatch({
        type: 'SET_AUTH',
        payload: {
          user: response.data.user,
          token: response.data.token,
        },
      });
    } else {
      throw new Error(response.message || '登录失败');
    }
  }, []);

  const register = useCallback(async (username: string, password: string) => {
    const response = await authApi.register({ username, password });
    if (response.code === 0) {
      storage.setToken(response.data.token);
      storage.setUser(JSON.stringify(response.data.user));
      dispatch({
        type: 'SET_AUTH',
        payload: {
          user: response.data.user,
          token: response.data.token,
        },
      });
    } else {
      throw new Error(response.message || '注册失败');
    }
  }, []);

  const logout = useCallback(() => {
    storage.clear();
    dispatch({ type: 'LOGOUT' });
    window.location.href = '/login';
  }, []);

  const updateWechatConfig = useCallback(async (config: WechatConfig) => {
    const response = await authApi.updateWechatConfig(config);
    if (response.code === 0 && state.user) {
      const updatedUser: User = {
        ...state.user,
        wechat_config: response.data,
      };
      storage.setUser(JSON.stringify(updatedUser));
      dispatch({ type: 'UPDATE_USER', payload: updatedUser });
    } else {
      throw new Error(response.message || '保存配置失败');
    }
  }, [state.user]);

  return (
    <AuthContext.Provider
      value={{
        ...state,
        login,
        register,
        logout,
        updateWechatConfig,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextType {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
}
