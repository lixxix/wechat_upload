import { useState, useEffect } from 'react';

interface MessageState {
  show: boolean;
  text: string;
  type: 'success' | 'error';
}

export function useMessage() {
  const [message, setMessage] = useState<MessageState>({
    show: false,
    text: '',
    type: 'success',
  });

  const showMessage = (text: string, type: 'success' | 'error' = 'success') => {
    setMessage({ show: true, text, type });
  };

  const hideMessage = () => {
    setMessage((prev) => ({ ...prev, show: false }));
  };

  useEffect(() => {
    if (message.show) {
      const timer = setTimeout(hideMessage, 5000);
      return () => clearTimeout(timer);
    }
  }, [message.show]);

  return { message, showMessage, hideMessage };
}

interface MessageProps {
  message: MessageState;
  onClose?: () => void;
}

export function Message({ message, onClose }: MessageProps) {
  if (!message.show) return null;

  const bgColor = message.type === 'error' ? 'bg-red-100' : 'bg-green-100';
  const textColor = message.type === 'error' ? 'text-red-700' : 'text-green-700';
  const borderColor = message.type === 'error' ? 'border-red-300' : 'border-green-300';

  return (
    <div
      className={`${bgColor} ${textColor} ${borderColor} border rounded-lg px-4 py-3 mb-5 text-sm`}
    >
      <div className="flex items-center justify-between">
        <span>{message.text}</span>
        {onClose && (
          <button
            onClick={onClose}
            className="ml-3 text-current opacity-70 hover:opacity-100"
          >
            &times;
          </button>
        )}
      </div>
    </div>
  );
}
