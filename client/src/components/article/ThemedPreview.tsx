interface ThemedPreviewProps {
  htmlContent: string;
  className?: string;
}

export function ThemedPreview({ htmlContent, className = '' }: ThemedPreviewProps) {
  return (
    <div
      className={`themed-preview ${className}`}
      dangerouslySetInnerHTML={{ __html: htmlContent }}
    />
  );
}
