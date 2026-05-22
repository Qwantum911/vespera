import { useEffect } from 'react';
import BottomSheet from '@/components/BottomSheet';
import { Bell, CheckCircle, XCircle, CalendarCheck } from 'lucide-react';
import { useNotifications, useMarkNotificationsRead } from '@/lib/queries';
import { useQueryClient } from '@tanstack/react-query';
import { timeAgo } from '@/lib/utils';
import { getCategoryPlaceholder } from '@/lib/utils';
import type { NotificationResponse } from '@/types/api';

interface NotificationsPanelProps {
  isOpen: boolean;
  onClose: () => void;
}

function NotifIcon({ type }: { type: NotificationResponse['type'] }) {
  if (type === 'booking_approved') return (
    <div className="absolute -bottom-1 -right-1 w-5 h-5 rounded-full bg-green-500 flex items-center justify-center">
      <CheckCircle size={12} className="text-white" />
    </div>
  );
  if (type === 'booking_declined') return (
    <div className="absolute -bottom-1 -right-1 w-5 h-5 rounded-full bg-danger flex items-center justify-center">
      <XCircle size={12} className="text-white" />
    </div>
  );
  return (
    <div className="absolute -bottom-1 -right-1 w-5 h-5 rounded-full bg-primary flex items-center justify-center">
      <CalendarCheck size={11} className="text-white" />
    </div>
  );
}

export default function NotificationsPanel({ isOpen, onClose }: NotificationsPanelProps) {
  const { data: notifications = [] } = useNotifications();
  const markRead = useMarkNotificationsRead();
  const qc = useQueryClient();

  useEffect(() => {
    if (!isOpen) return;
    qc.invalidateQueries({ queryKey: ['notifications'] });
    markRead.mutate();
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isOpen]);

  return (
    <BottomSheet isOpen={isOpen} onClose={onClose} title="Уведомления" fullHeight>
      {notifications.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-12 text-center px-6">
          <div className="w-14 h-14 rounded-full bg-gray-100 flex items-center justify-center mb-3">
            <Bell size={24} className="text-gray-400" />
          </div>
          <p className="text-sm text-gray-500">Уведомлений пока нет</p>
          <p className="text-xs text-gray-400 mt-1">Здесь появятся статусы бронирований</p>
        </div>
      ) : (
        <div className="px-4 pb-4 space-y-3">
          {notifications.map((notif) => (
            <div
              key={notif.id}
              className={`bg-white rounded-2xl p-3 shadow-card flex gap-3 ${!notif.read ? 'ring-1 ring-primary/20' : ''}`}
            >
              <div className="relative shrink-0">
                <div className="w-12 h-12 rounded-xl overflow-hidden bg-gray-100">
                  <img
                    src={getCategoryPlaceholder('другое')}
                    alt=""
                    className="w-full h-full object-cover opacity-60"
                  />
                </div>
                <NotifIcon type={notif.type} />
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-start justify-between gap-2">
                  <p className="text-sm font-semibold text-brand leading-snug">{notif.title}</p>
                  <span className="text-[10px] text-gray-400 shrink-0 mt-0.5">{timeAgo(notif.created_at)}</span>
                </div>
                <p className="text-xs text-gray-500 mt-0.5 line-clamp-2">{notif.body}</p>
              </div>
            </div>
          ))}
        </div>
      )}
    </BottomSheet>
  );
}
