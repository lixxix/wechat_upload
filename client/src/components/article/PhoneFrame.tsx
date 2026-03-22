import { PhoneStatusBar } from './PhoneStatusBar';

interface PhoneFrameProps {
  children: React.ReactNode;
  className?: string;
  notchStyle?: 'dynamic-island' | 'notch';
}

export function PhoneFrame({
  children,
  className = '',
  notchStyle = 'dynamic-island',
}: PhoneFrameProps) {
  return (
    <div
      className={`inline-block bg-neutral-900 rounded-[3rem] p-2 shadow-2xl ${className}`}
    >
      {/* Inner bezel/screen area */}
      <div className="relative bg-neutral-800 rounded-[2.5rem] overflow-hidden">
        {/* Status Bar */}
        <PhoneStatusBar className="absolute top-0 left-0 right-0 z-10 bg-transparent" />

        {/* Dynamic Island or Notch */}
        {notchStyle === 'dynamic-island' ? (
          <div className="absolute top-2 left-1/2 -translate-x-1/2 z-20">
            <div className="bg-black h-8 w-28 rounded-full" />
          </div>
        ) : (
          <div className="absolute top-2 left-1/2 -translate-x-1/2 z-20">
            <div className="bg-black h-7 w-40 rounded-b-xl" />
          </div>
        )}

        {/* Screen content area */}
        <div className="pt-12">
          {children}
        </div>

        {/* Home indicator */}
        <div className="absolute bottom-1 left-1/2 -translate-x-1/2 w-32 h-1 bg-white/30 rounded-full" />
      </div>
    </div>
  );
}
