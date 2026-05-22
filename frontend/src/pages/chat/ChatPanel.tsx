import BottomSheet from '@/components/BottomSheet';
import { cn, timeAgo } from '@/lib/utils';
import { useInboxMessages, useSentMessages } from '@/lib/queries';
import { useState } from 'react';

interface ChatPanelProps {
  isOpen: boolean;
  onClose: () => void;
}

type ChatTab = 'incoming' | 'outgoing';

export default function ChatPanel({ isOpen, onClose }: ChatPanelProps) {
  const [tab, setTab] = useState<ChatTab>('incoming');
  const { data: inboxMsgs = [] } = useInboxMessages();
  const { data: sentMsgs = [] } = useSentMessages();

  return (
    <BottomSheet isOpen={isOpen} onClose={onClose} title="Чаты" fullHeight>
      <div className="flex border-b border-gray-100 mx-5 mb-1">
        {([
          { id: 'incoming' as ChatTab, label: 'Входящие', count: inboxMsgs.length },
          { id: 'outgoing' as ChatTab, label: 'Исходящие', count: sentMsgs.length },
        ]).map(({ id, label, count }) => (
          <button
            key={id}
            onClick={() => setTab(id)}
            className={cn(
              'flex-1 py-3 text-sm font-medium border-b-2 transition',
              tab === id ? 'border-brand text-brand' : 'border-transparent text-gray-400'
            )}
          >
            {label}
            {count > 0 && (
              <span className="ml-1.5 px-1.5 py-0.5 bg-primary text-white rounded-full text-[10px]">
                {count}
              </span>
            )}
          </button>
        ))}
      </div>

      {tab === 'incoming' ? (
        inboxMsgs.length === 0 ? (
          <div className="flex flex-col items-center justify-center py-12 text-center">
            <span className="text-4xl mb-3">💬</span>
            <p className="text-sm text-gray-500">Входящих сообщений нет</p>
            <p className="text-xs text-gray-400 mt-1">Здесь появятся сообщения от покупателей</p>
          </div>
        ) : (
          <div className="divide-y divide-gray-50">
            {inboxMsgs.map((msg) => (
              <div key={msg.id} className="w-full flex items-center gap-3 px-5 py-3.5 text-left">
                <div className="w-11 h-11 rounded-full bg-gray-200 flex items-center justify-center shrink-0">
                  <span className="text-gray-400 text-lg">👤</span>
                </div>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm font-semibold text-brand">
                      {msg.buyer_phone}
                      <span className="font-normal text-gray-500"> ({msg.listing_title})</span>
                    </span>
                    <span className="text-xs text-gray-400 shrink-0">{timeAgo(msg.sent_at)}</span>
                  </div>
                  <p className="text-xs text-gray-500 mt-0.5 truncate">{msg.message}</p>
                </div>
              </div>
            ))}
          </div>
        )
      ) : sentMsgs.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-12 text-center">
          <span className="text-4xl mb-3">💬</span>
          <p className="text-sm text-gray-500">Вы ещё не писали продавцам</p>
          <p className="text-xs text-gray-400 mt-1">Откройте объявление и нажмите «Написать продавцу»</p>
        </div>
      ) : (
        <div className="divide-y divide-gray-50">
          {sentMsgs.map((msg) => (
            <div key={msg.id} className="w-full flex items-center gap-3 px-5 py-3.5 text-left">
              <div className="w-11 h-11 rounded-full bg-primary/10 flex items-center justify-center shrink-0">
                <span className="text-primary text-lg">📦</span>
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-center justify-between gap-2">
                  <span className="text-sm font-semibold text-brand line-clamp-1">{msg.listing_title}</span>
                  <span className="text-xs text-gray-400 shrink-0">{timeAgo(msg.sent_at)}</span>
                </div>
                <p className="text-xs text-gray-500 mt-0.5 truncate">Вы: {msg.message}</p>
              </div>
            </div>
          ))}
        </div>
      )}
    </BottomSheet>
  );
}
