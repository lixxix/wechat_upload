import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { Button } from '../components/common/Button';
import { Input } from '../components/common/Input';
import { Message, useMessage } from '../components/common/Message';
import { useAuth } from '../context/AuthContext';

interface LoginForm {
  username: string;
  password: string;
}

export function LoginPage() {
  const [isLogin, setIsLogin] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const { message, showMessage } = useMessage();
  const { login, register } = useAuth();
  const navigate = useNavigate();

  const {
    register: registerForm,
    handleSubmit,
    formState: { errors },
    reset,
  } = useForm<LoginForm>();

  const onSubmit = async (data: LoginForm) => {
    setIsSubmitting(true);
    try {
      if (isLogin) {
        await login(data.username, data.password);
        showMessage('登录成功！正在跳转...', 'success');
      } else {
        await register(data.username, data.password);
        showMessage('注册成功！正在跳转...', 'success');
      }
      setTimeout(() => navigate('/dashboard'), 1000);
    } catch (error) {
      showMessage(error instanceof Error ? error.message : '操作失败', 'error');
    } finally {
      setIsSubmitting(false);
    }
  };

  const toggleMode = () => {
    setIsLogin(!isLogin);
    reset();
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#667eea] to-[#764ba2] flex items-center justify-center p-5">
      <div className="bg-white rounded-xl shadow-2xl w-full max-w-md p-8">
        <div className="text-center mb-7">
          <h1 className="text-2xl font-bold text-gray-800 mb-1">
            {isLogin ? '登录' : '注册'}
          </h1>
          <p className="text-gray-500 text-sm">
            {isLogin ? '微信公众号管理平台' : '创建新账号'}
          </p>
        </div>

        <Message message={message} />

        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <Input
            label="用户名"
            type="text"
            placeholder="请输入用户名"
            error={errors.username?.message}
            {...registerForm('username', {
              required: '请输入用户名',
              minLength: { value: 3, message: '用户名至少3个字符' },
              maxLength: { value: 64, message: '用户名最多64个字符' },
            })}
          />

          <Input
            label="密码"
            type="password"
            placeholder="请输入密码"
            error={errors.password?.message}
            {...registerForm('password', {
              required: '请输入密码',
              minLength: { value: 6, message: '密码至少6个字符' },
            })}
          />

          <Button
            type="submit"
            className="w-full mt-6"
            isLoading={isSubmitting}
          >
            {isLogin ? '登录' : '注册'}
          </Button>
        </form>

        <div className="text-center mt-5">
          <button
            type="button"
            onClick={toggleMode}
            className="text-sm text-purple-600 hover:text-purple-700 hover:underline"
          >
            {isLogin ? '还没有账号？立即注册' : '已有账号？立即登录'}
          </button>
        </div>
      </div>
    </div>
  );
}
