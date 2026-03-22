import type { ReactNode } from 'react';

interface PageContainerProps {
  children: ReactNode;
}

export function PageContainer({ children }: PageContainerProps) {
  return (
    <main className="max-w-5xl mx-auto px-5 py-10">
      {children}
    </main>
  );
}
