import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';

interface ArticlePreviewProps {
  content: string;
  className?: string;
}

export function ArticlePreview({ content }: ArticlePreviewProps) {
  return (
      <div
        className="
          mx-auto overflow-auto
          px-4 py-3
          bg-white rounded-xl
          prose prose-sm prose-headings:mt-2 prose-p:my-2
          prose-img:mx-auto prose-img:rounded-lg
        "
      >
        <ReactMarkdown remarkPlugins={[remarkGfm]}>{content}</ReactMarkdown>
      </div>
  );
}
