import { useEffect, useRef, ReactNode } from 'react';
import { X } from 'lucide-react';

interface BottomSheetProps {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
  fullHeight?: boolean;
}

export default function BottomSheet({
  isOpen,
  onClose,
  title,
  children,
  fullHeight = false,
}: BottomSheetProps) {
  const sheetRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!isOpen) return;
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', handleKey);
    return () => window.removeEventListener('keydown', handleKey);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  return (
    <div className="absolute inset-0 z-50 flex flex-col justify-end">
      <div
        className="absolute inset-0 overlay-backdrop"
        onClick={onClose}
      />
      <div
        ref={sheetRef}
        className={`relative bg-white rounded-t-3xl shadow-sheet flex flex-col ${
          fullHeight ? 'h-[92%]' : 'max-h-[88%]'
        }`}
        style={{ animation: 'slideUp 280ms cubic-bezier(0.32, 0.72, 0, 1)' }}
      >
        <div className="flex items-center justify-between px-5 pt-4 pb-3 shrink-0">
          <div className="w-10 h-1 bg-gray-200 rounded-full absolute left-1/2 -translate-x-1/2 top-3" />
          <h2 className="text-xl font-bold text-brand mt-2">{title}</h2>
          <button
            onClick={onClose}
            className="w-8 h-8 rounded-full bg-gray-100 flex items-center justify-center mt-2"
          >
            <X size={16} className="text-gray-600" />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto sheet-scroll">
          {children}
        </div>
      </div>

      <style>{`
        @keyframes slideUp {
          from { transform: translateY(100%); }
          to { transform: translateY(0); }
        }
      `}</style>
    </div>
  );
}
