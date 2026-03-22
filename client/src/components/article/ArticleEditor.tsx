import { useRef } from 'react';
import {
  Bold,
  Italic,
  Heading1,
  Heading2,
  List,
  ListOrdered,
  Link,
  Code,
} from 'lucide-react';

interface ArticleEditorProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
}

interface ToolbarButton {
  icon: React.ReactNode;
  label: string;
  action: (text: string, start: number, end: number) => { text: string; start: number; end: number };
}

export function ArticleEditor({
  value,
  onChange,
  placeholder = '输入文章内容...',
}: ArticleEditorProps) {
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const insertText = (
    before: string,
    after: string = '',
    placeholder: string = ''
  ) => {
    const textarea = textareaRef.current;
    if (!textarea) return;

    const start = textarea.selectionStart;
    const end = textarea.selectionEnd;
    const selectedText = value.substring(start, end) || placeholder;

    const newText =
      value.substring(0, start) +
      before +
      selectedText +
      after +
      value.substring(end);

    onChange(newText);

    setTimeout(() => {
      textarea.focus();
      const newCursorPos = start + before.length + selectedText.length + after.length;
      textarea.setSelectionRange(
        start + before.length,
        newCursorPos
      );
    }, 0);
  };

  const toolbarButtons: ToolbarButton[] = [
    {
      icon: <Bold className="w-4 h-4" />,
      label: '粗体',
      action: () => {
        insertText('**', '**', '粗体文字');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <Italic className="w-4 h-4" />,
      label: '斜体',
      action: () => {
        insertText('*', '*', '斜体文字');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <Heading1 className="w-4 h-4" />,
      label: '标题1',
      action: () => {
        insertText('\n# ', '\n', '标题');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <Heading2 className="w-4 h-4" />,
      label: '标题2',
      action: () => {
        insertText('\n## ', '\n', '标题');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <List className="w-4 h-4" />,
      label: '无序列表',
      action: () => {
        insertText('\n- ', '\n', '列表项');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <ListOrdered className="w-4 h-4" />,
      label: '有序列表',
      action: () => {
        insertText('\n1. ', '\n', '列表项');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <Link className="w-4 h-4" />,
      label: '链接',
      action: () => {
        insertText('[', '](url)', '链接文字');
        return { text: '', start: 0, end: 0 };
      },
    },
    {
      icon: <Code className="w-4 h-4" />,
      label: '代码',
      action: () => {
        insertText('`', '`', '代码');
        return { text: '', start: 0, end: 0 };
      },
    },
  ];

  return (
    <div className="border border-gray-300 rounded-lg overflow-hidden">
      <div className="bg-gray-50 px-3 py-2 border-b border-gray-300 flex items-center gap-1">
        {toolbarButtons.map((btn, index) => (
          <button
            key={index}
            type="button"
            onClick={() => btn.action('', 0, 0)}
            className="p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-200 rounded"
            title={btn.label}
          >
            {btn.icon}
          </button>
        ))}
      </div>

      <textarea
        ref={textareaRef}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="w-full min-h-64 p-4 resize-y focus:outline-none"
      />
    </div>
  );
}