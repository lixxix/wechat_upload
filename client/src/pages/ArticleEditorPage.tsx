import { ArrowLeft, Eye, Save, Upload } from 'lucide-react';
import { useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { previewApi, themeApi } from '../api/theme';
import { articleApi } from '../api/article';
import { ArticleEditor } from '../components/article/ArticleEditor';
import { CoverImagePicker } from '../components/article/CoverImagePicker';
import { PhoneFrame } from '../components/article/PhoneFrame';
import { ThemedPreview } from '../components/article/ThemedPreview';
import { Button } from '../components/common/Button';
import { Input } from '../components/common/Input';
import { Message, useMessage } from '../components/common/Message';
import { PageContainer } from '../components/layout/PageContainer';
import { useArticles } from '../hooks/useArticles';
import { getThemeColor } from '../utils/themeColors';
import type { Theme } from '../types/theme';

function generateColorFallbackSvg(color: string, name: string): string {
  const encodedColor = encodeURIComponent(color);
  const encodedName = encodeURIComponent(name);
  return `data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 60"><rect fill="${encodedColor}" width="100" height="60"/><text x="50" y="35" text-anchor="middle" fill="white" font-size="10" font-family="system-ui">${encodedName}</text></svg>`;
}

export function ArticleEditorPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEditMode = Boolean(id);

  const { selectedArticle, fetchArticle, createArticle, updateArticle } =
    useArticles();

  const [formData, setFormData] = useState({
    title: '',
    author: '',
    digest: '',
    content: '',
    content_source_url: '',
    thumb_media_id: '',
    show_cover_pic: 1,
    url: '',
    thumb_url: '',
    public: false,
  });

  const { message: messageState, showMessage, hideMessage } = useMessage();
  const [isSaving, setIsSaving] = useState(false);
  const [themes, setThemes] = useState<Theme[]>([]);
  const [selectedThemeId, setSelectedThemeId] = useState<number | null>(null);
  const [showPreview, setShowPreview] = useState(false);
  const [previewHtml, setPreviewHtml] = useState<string>('');
  const [previewTitle, setPreviewTitle] = useState<string>('');
  const [isPreviewLoading, setIsPreviewLoading] = useState(false);
  const [isPublishing, setIsPublishing] = useState(false);

  // Load themes
  useEffect(() => {
    async function loadThemes() {
      try {
        const response = await themeApi.getThemes();
        if (response.code === 0 && response.data.themes.length > 0) {
          setThemes(response.data.themes);
          setSelectedThemeId(response.data.themes[0].theme_id);
        }
      } catch {
        console.error('Failed to load themes');
      }
    }
    loadThemes();
  }, []);

  useEffect(() => {
    if (isEditMode && id) {
      fetchArticle(parseInt(id, 10));
    }
  }, [isEditMode, id, fetchArticle]);

  useEffect(() => {
    if (isEditMode && selectedArticle) {
      setFormData({
        title: selectedArticle.title || '',
        author: selectedArticle.author || '',
        digest: selectedArticle.digest || '',
        content: selectedArticle.content || '',
        content_source_url: selectedArticle.content_source_url || '',
        thumb_media_id: selectedArticle.thumb_media_id || '',
        show_cover_pic: selectedArticle.show_cover_pic ?? 1,
        url: selectedArticle.url || '',
        thumb_url: selectedArticle.thumb_url || '',
        public: selectedArticle.public ?? false,
      });
    }
  }, [isEditMode, selectedArticle]);

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    const { name, value, type } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: type === 'checkbox' ? (e.target as HTMLInputElement).checked : value,
    }));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!formData.title.trim()) {
      showMessage('请输入文章标题', 'error');
      return;
    }
    if (!formData.author.trim()) {
      showMessage('请输入作者名称', 'error');
      return;
    }
    if (!formData.content.trim()) {
      showMessage('请输入文章内容', 'error');
      return;
    }

    setIsSaving(true);
    try {
      if (isEditMode && id) {
        await updateArticle({ id: parseInt(id, 10), ...formData });
        showMessage('文章更新成功', 'success');
        setTimeout(() => navigate(`/articles/${id}`), 1000);
      } else {
        const newArticle = await createArticle(formData);
        showMessage('文章创建成功', 'success');
        setTimeout(() => navigate(`/articles/${newArticle.id}`), 1000);
      }
    } catch (err) {
      showMessage(err instanceof Error ? err.message : '保存失败', 'error');
    } finally {
      setIsSaving(false);
    }
  };

  const handlePreview = async () => {
    if (!formData.content.trim()) {
      showMessage('请先输入文章内容', 'error');
      return;
    }
    if (!selectedThemeId) {
      showMessage('请选择主题', 'error');
      return;
    }

    // For new articles, we need to save first to get an ID
    let articleId: number;
    if (!isEditMode) {
      setIsSaving(true);
      try {
        const newArticle = await createArticle(formData);
        articleId = newArticle.id;
        // Update URL without navigation
        window.history.replaceState(null, '', `/articles/${articleId}/edit`);
      } catch (err) {
        showMessage(err instanceof Error ? err.message : '保存失败', 'error');
        setIsSaving(false);
        return;
      } finally {
        setIsSaving(false);
      }
    } else {
      articleId = parseInt(id!, 10);
    }

    setIsPreviewLoading(true);
    try {
      const response = await previewApi.previewArticle({
        article_id: articleId,
        theme_id: selectedThemeId,
      });
      if (response.code === 0) {
        setPreviewHtml(response.data.html_content);
        setPreviewTitle(response.data.article_title);
        setShowPreview(true);
      } else {
        showMessage('预览失败: ' + response.message, 'error');
      }
    } catch {
      showMessage('预览请求失败', 'error');
    } finally {
      setIsPreviewLoading(false);
    }
  };

  const handlePublish = async () => {
    if (!formData.title.trim()) {
      showMessage('请输入文章标题', 'error');
      return;
    }
    if (!formData.content.trim()) {
      showMessage('请输入文章内容', 'error');
      return;
    }
    if (!selectedThemeId) {
      showMessage('请选择主题', 'error');
      return;
    }


    // 保存当前文章
    let articleId: number;
    if (!isEditMode) {
      setIsPublishing(true);
      try {
        const newArticle = await createArticle(formData);
        articleId = newArticle.id;
        window.history.replaceState(null, '', `/articles/${articleId}/edit`);
      } catch (err) {
        showMessage(err instanceof Error ? err.message : '保存失败', 'error');
        setIsPublishing(false);
        return;
      }
    } else {
      articleId = parseInt(id!, 10);
      // 确保文章已保存
      setIsPublishing(true);
      try {
        await updateArticle({ id: articleId, ...formData });
      } catch (err) {
        showMessage(err instanceof Error ? err.message : '保存失败', 'error');
        setIsPublishing(false);
        return;
      }
    }

    try {
      const response = await articleApi.publishArticle({
        article_id: articleId,
        theme_id: selectedThemeId,
      });
      if (response.code === 0) {
        if (response.data.is_update) {
          showMessage(`更新成功！已更新 ${response.data.image_count} 张图片到微信草稿箱`, 'success');
        } else {
          showMessage(`发布成功！已上传 ${response.data.image_count} 张图片到微信草稿箱`, 'success');
        }
      } else {
        showMessage('发布失败: ' + response.message, 'error');
      }
    } catch {
      showMessage('发布请求失败', 'error');
    } finally {
      setIsPublishing(false);
    }
  };

  return (
    <PageContainer>
      <div className="max-w-4xl mx-auto space-y-6">
        <div className="flex items-center gap-4">
          <Button
            variant="secondary"
            onClick={() => navigate(-1)}
            leftIcon={<ArrowLeft className="w-4 h-4" />}
          >
            返回
          </Button>
          <h1 className="text-2xl font-semibold text-gray-900">
            {isEditMode ? '编辑文章' : '新建文章'}
          </h1>
        </div>

        <Message message={messageState} onClose={hideMessage} />

        <form onSubmit={handleSubmit} className="space-y-6 bg-white p-6 rounded-lg shadow">
          <div className="grid grid-cols-2 gap-4">
            <div className="col-span-2">
              <Input
                label="文章标题"
                name="title"
                value={formData.title}
                onChange={handleChange}
                placeholder="输入文章标题"
                required
              />
            </div>
            <Input
              label="作者"
              name="author"
              value={formData.author}
              onChange={handleChange}
              placeholder="输入作者名称"
              required
            />
            <div className="col-span-2">
              <Input
                label="摘要"
                name="digest"
                value={formData.digest}
                onChange={handleChange}
                placeholder="输入文章摘要（可选）"
              />
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              文章内容（Markdown）
            </label>
            <ArticleEditor
              value={formData.content}
              onChange={(content) => setFormData((prev) => ({ ...prev, content }))}
              placeholder="输入文章内容，支持 Markdown 格式..."
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              选择主题
            </label>
            <div className="grid grid-cols-3 gap-3">
              {themes.map((theme) => (
                <button
                  key={theme.theme_id}
                  type="button"
                  onClick={() => setSelectedThemeId(theme.theme_id)}
                  className={`relative rounded-lg overflow-hidden border-2 transition-all ${
                    selectedThemeId === theme.theme_id
                      ? 'border-indigo-500 ring-2 ring-indigo-200'
                      : 'border-gray-200 hover:border-gray-300'
                  }`}
                >
                  <img
                    src={theme.cover}
                    alt={theme.name}
                    className="w-full h-24 object-cover"
                    onError={(e) => {
                      const color = getThemeColor(theme.theme_id);
                      (e.target as HTMLImageElement).src = generateColorFallbackSvg(color, theme.name);
                    }}
                  />
                  <div className="absolute bottom-0 left-0 right-0 bg-linear-to-t from-black/60 to-transparent p-2">
                    <p className="text-white text-xs font-medium truncate">{theme.name}</p>
                  </div>
                  {selectedThemeId === theme.theme_id && (
                    <div className="absolute top-2 right-2 w-5 h-5 bg-indigo-500 rounded-full flex items-center justify-center">
                      <svg className="w-3 h-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={3} d="M5 13l4 4L19 7" />
                      </svg>
                    </div>
                  )}
                </button>
              ))}
            </div>
          </div>

          <div className="flex justify-end">
            <Button
              type="button"
              variant="secondary"
              onClick={handlePreview}
              disabled={isPreviewLoading}
              leftIcon={<Eye className="w-4 h-4" />}
            >
              {isPreviewLoading ? '预览中...' : '预览效果'}
            </Button>
          </div>

          <CoverImagePicker
            value={formData.thumb_url}
            onChange={(thumb_url) => setFormData((prev) => ({ ...prev, thumb_url }))}
            onMediaIdChange={(media_id) => setFormData((prev) => ({ ...prev, thumb_media_id: media_id }))}
          />

          <div className="flex items-center gap-6">
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                name="show_cover_pic"
                checked={formData.show_cover_pic === 1}
                onChange={(e) =>
                  setFormData((prev) => ({
                    ...prev,
                    show_cover_pic: e.target.checked ? 1 : 0,
                  }))
                }
                className="w-4 h-4 text-indigo-600 rounded"
              />
              <span className="text-sm text-gray-700">显示封面图</span>
            </label>
            <label className="flex items-center gap-2">
              <input
                type="checkbox"
                name="public"
                checked={formData.public}
                onChange={handleChange}
                className="w-4 h-4 text-indigo-600 rounded"
              />
              <span className="text-sm text-gray-700">立即发布</span>
            </label>
          </div>

          <div className="flex justify-end gap-3 pt-4 border-t">
            <Button
              type="button"
              variant="secondary"
              onClick={() => navigate(-1)}
            >
              取消
            </Button>
            <Button
              type="button"
              disabled={isPublishing}
              onClick={handlePublish}
              leftIcon={<Upload className="w-4 h-4" />}
            >
              {isPublishing ? '发布中...' : (selectedArticle?.draft_id ? '更新草稿' : '发布到微信')}
            </Button>
            <Button
              type="submit"
              disabled={isSaving}
              leftIcon={<Save className="w-4 h-4" />}
            >
              {isSaving ? '保存中...' : '保存'}
            </Button>
          </div>
        </form>
      </div>

      {/* Preview Modal */}
      {showPreview && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white rounded-lg shadow-xl max-w-3xl w-full/80% max-h-[90vh] overflow-auto">
            <div className="flex items-center justify-between p-4 border-b sticky">
              <h2 className="text-xl font-semibold">{previewTitle} - 预览效果</h2>
              <button
                onClick={() => setShowPreview(false)}
                className="text-gray-500 hover:text-gray-700 text-2xl leading-none"
              >
                &times;
              </button>
            </div>
            <div className="p-4 flex justify-center">
              <PhoneFrame>
                <div className="overflow-auto w-[450px] bg-white p-6">
                  <ThemedPreview htmlContent={previewHtml} />
                </div>
              </PhoneFrame>
            </div>
          </div>
        </div>
      )}
    </PageContainer>
  );
}