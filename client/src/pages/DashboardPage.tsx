import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { Upload, List, FileText, Edit3 } from 'lucide-react';
import { Header } from '../components/layout/Header';
import { PageContainer } from '../components/layout/PageContainer';
import { Button } from '../components/common/Button';
import { Input } from '../components/common/Input';
import { Message, useMessage } from '../components/common/Message';
import { useAuth } from '../context/AuthContext';
import { maskString } from '../utils/storage';

interface ConfigFormData {
  app_id: string;
  app_secret: string;
  api_url: string;
  nickname: string;
}

export function DashboardPage() {
  const { user, updateWechatConfig } = useAuth();
  const { message, showMessage } = useMessage();
  const [isEditing, setIsEditing] = useState(false);
  const [isSaving, setIsSaving] = useState(false);

  const { register, handleSubmit, reset } = useForm<ConfigFormData>();

  const wechatConfig = user?.wechat_config;

  const getStatusInfo = () => {
    if (!wechatConfig?.app_id) {
      return { class: 'bg-gray-100 text-gray-500', text: '未配置' };
    }
    if (wechatConfig.is_active) {
      return { class: 'bg-green-100 text-green-600', text: '已激活' };
    }
    return { class: 'bg-orange-100 text-orange-500', text: '未激活' };
  };

  const onSubmit = async (data: ConfigFormData) => {
    setIsSaving(true);
    try {
      await updateWechatConfig({
        app_id: data.app_id,
        app_secret: data.app_secret,
        api_url: data.api_url,
        nickname: data.nickname,
        is_active: false,
      });
      showMessage('配置保存成功', 'success');
      setIsEditing(false);
    } catch (error) {
      showMessage(error instanceof Error ? error.message : '保存失败', 'error');
    } finally {
      setIsSaving(false);
    }
  };

  const showEditForm = () => {
    if (wechatConfig) {
      reset({
        app_id: wechatConfig.app_id,
        app_secret: wechatConfig.app_secret,
        api_url: wechatConfig.api_url || 'https://api.weixin.qq.com',
        nickname: wechatConfig.nickname || '',
      });
    } else {
      reset({
        app_id: '',
        app_secret: '',
        api_url: 'https://api.weixin.qq.com',
        nickname: '',
      });
    }
    setIsEditing(true);
  };

  const statusInfo = getStatusInfo();

  return (
    <div className="min-h-screen bg-gray-50">
      <Header />

      <PageContainer>
        <Message message={message} />

        {/* WeChat Config Card */}
        <div className="bg-white rounded-xl shadow-sm p-6 mb-6">
          <div className="flex justify-between items-center mb-5 pb-4 border-b border-gray-100">
            <h2 className="text-lg font-medium text-gray-800">微信配置</h2>
            <span className={`px-3 py-1 rounded-full text-xs font-medium ${statusInfo.class}`}>
              {statusInfo.text}
            </span>
          </div>

          {!isEditing ? (
            <div>
              {wechatConfig?.app_id ? (
                <div className="grid grid-cols-2 gap-4">
                  <div className="p-4 bg-gray-50 rounded-lg">
                    <p className="text-xs text-gray-400 mb-1">AppID</p>
                    <p className="text-sm text-gray-800 break-all">
                      {maskString(wechatConfig.app_id)}
                    </p>
                  </div>
                  <div className="p-4 bg-gray-50 rounded-lg">
                    <p className="text-xs text-gray-400 mb-1">API地址</p>
                    <p className="text-sm text-gray-800">
                      {wechatConfig.api_url || '-'}
                    </p>
                  </div>
                  <div className="p-4 bg-gray-50 rounded-lg">
                    <p className="text-xs text-gray-400 mb-1">公众号昵称</p>
                    <p className="text-sm text-gray-800">
                      {wechatConfig.nickname || '-'}
                    </p>
                  </div>
                  <div className="p-4 bg-gray-50 rounded-lg">
                    <p className="text-xs text-gray-400 mb-1">状态</p>
                    <p className="text-sm text-gray-800">
                      {wechatConfig.is_active ? '已激活' : '未激活'}
                    </p>
                  </div>
                </div>
              ) : (
                <div className="text-center py-8 text-gray-400">
                  <p>暂无配置信息</p>
                </div>
              )}

              <div className="mt-5">
                <Button onClick={showEditForm} leftIcon={<Edit3 className="w-4 h-4" />}>
                  {wechatConfig?.app_id ? '编辑配置' : '添加配置'}
                </Button>
              </div>
            </div>
          ) : (
            <form onSubmit={handleSubmit(onSubmit)} className="grid grid-cols-2 gap-4">
              <Input
                label="AppID"
                placeholder="请输入微信公众号AppID"
                {...register('app_id', { required: '请输入AppID' })}
              />
              <Input
                label="AppSecret"
                type="password"
                placeholder="请输入微信公众号AppSecret"
                {...register('app_secret', { required: '请输入AppSecret' })}
              />
              <Input
                label="API地址"
                placeholder="请输入微信API地址"
                {...register('api_url')}
              />
              <Input
                label="公众号昵称（可选）"
                placeholder="请输入公众号昵称"
                {...register('nickname')}
              />

              <div className="col-span-2 flex gap-3 mt-2">
                <Button type="submit" isLoading={isSaving}>
                  保存配置
                </Button>
                <Button
                  type="button"
                  variant="secondary"
                  onClick={() => setIsEditing(false)}
                >
                  取消
                </Button>
              </div>
            </form>
          )}
        </div>

        {/* Material Management Card */}
        <div className="bg-white rounded-xl shadow-sm p-6">
          <div className="flex justify-between items-center mb-5 pb-4 border-b border-gray-100">
            <h2 className="text-lg font-medium text-gray-800">素材管理</h2>
          </div>

          <div className="flex flex-wrap gap-3">
            <Button variant="secondary" leftIcon={<Upload className="w-4 h-4" />}>
              上传素材
            </Button>
            <Button variant="secondary" leftIcon={<List className="w-4 h-4" />}>
              素材列表
            </Button>
            <Button variant="secondary" leftIcon={<FileText className="w-4 h-4" />}>
              草稿箱
            </Button>
          </div>
        </div>
      </PageContainer>
    </div>
  );
}
