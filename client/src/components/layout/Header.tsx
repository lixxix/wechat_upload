import { LogOut, FileText } from 'lucide-react';
import { Link, useLocation } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import { Button } from '../common/Button';

export function Header() {
  const { user, logout } = useAuth();
  const location = useLocation();

  const isActive = (path: string) => location.pathname.startsWith(path);

  return (
    <header className="bg-gradient-to-r from-[#667eea] to-[#764ba2] text-white px-8 py-5 flex justify-between items-center shadow-lg">
      <div className="flex items-center gap-8">
        <h1 className="text-xl font-semibold">微信公众号管理平台</h1>
        <nav className="flex items-center gap-6">
          <Link
            to="/dashboard"
            className={`text-sm font-medium transition-colors ${
              location.pathname === '/dashboard'
                ? 'text-white'
                : 'text-white/70 hover:text-white'
            }`}
          >
            仪表盘
          </Link>
          <Link
            to="/articles"
            className={`inline-flex items-center gap-1 text-sm font-medium transition-colors ${
              isActive('/articles')
                ? 'text-white'
                : 'text-white/70 hover:text-white'
            }`}
          >
            <FileText className="w-4 h-4" />
            文章管理
          </Link>
        </nav>
      </div>
      <div className="flex items-center gap-5">
        <span className="text-sm">{user?.username || '加载中...'}</span>
        <Button
          variant="secondary"
          size="sm"
          onClick={logout}
          leftIcon={<LogOut className="w-4 h-4" />}
          className="!bg-white/20 !text-white hover:!bg-white/30 !border-0"
        >
          退出登录
        </Button>
      </div>
    </header>
  );
}
