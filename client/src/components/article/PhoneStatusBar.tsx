interface PhoneStatusBarProps {
  className?: string;
}

export function PhoneStatusBar({ className = '' }: PhoneStatusBarProps) {
  return (
    <div
      className={`flex items-center justify-between px-6 py-1 text-white text-xs ${className}`}
    >
      {/* Time - Center */}
      <span className="font-medium">9:41</span>

      {/* Right side icons */}
      <div className="flex items-center gap-1">
        {/* Signal bars */}
        <svg
          className="w-4 h-4"
          viewBox="0 0 24 24"
          fill="currentColor"
        >
          <rect x="1" y="14" width="4" height="8" rx="1" />
          <rect x="7" y="10" width="4" height="12" rx="1" />
          <rect x="13" y="6" width="4" height="16" rx="1" />
          <rect x="19" y="2" width="4" height="20" rx="1" />
        </svg>

        {/* WiFi */}
        <svg
          className="w-4 h-4"
          viewBox="0 0 24 24"
          fill="currentColor"
        >
          <path d="M12 18c1.1 0 2 .9 2 2s-.9 2-2 2-2-.9-2-2 .9-2 2-2zm-5.27-4.44l1.42 1.42a6.01 6.01 0 017.7 0l1.42-1.42a8.01 8.01 0 00-10.54 0zm-2.83-2.83l1.42 1.42a9.99 9.99 0 0113.36 0l1.42-1.42c-4.49-4.49-11.71-4.49-16.2 0zm-2.83-2.83l1.42 1.42a14 14 0 0118.02 0l1.42-1.42a16 16 0 00-20.86 0z" />
        </svg>

        {/* Battery */}
        <svg
          className="w-5 h-5"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
        >
          <rect x="2" y="7" width="18" height="10" rx="2" />
          <path d="M22 11v2" strokeLinecap="round" />
          <rect x="4" y="9" width="12" height="6" fill="currentColor" rx="1" />
        </svg>
      </div>
    </div>
  );
}
