import { Home, MessageCircle, Plus, Bell, User } from 'lucide-react';
import { cn } from '@/lib/utils';
import { useUnreadCount } from '@/lib/queries';

export type NavTab = 'home' | 'chat' | 'notifications' | 'profile';

interface BottomNavProps {
  active: NavTab;
  onTabChange: (tab: NavTab) => void;
  onCreatePress: () => void;
}

const tabs = [
  { id: 'home' as const, icon: Home, label: 'Главная' },
  { id: 'chat' as const, icon: MessageCircle, label: 'Чат' },
];

const tabsRight = [
  { id: 'notifications' as const, icon: Bell, label: 'Уведомления' },
  { id: 'profile' as const, icon: User, label: 'Профиль' },
];

export default function BottomNav({ active, onTabChange, onCreatePress }: BottomNavProps) {
  const { data } = useUnreadCount();
  const unread = data?.count ?? 0;

  return (
    <div className="shrink-0 bg-white border-t border-gray-100 px-2 pb-6 pt-2 flex items-center justify-around shadow-nav">
      {tabs.map((tab) => (
        <button
          key={tab.id}
          onClick={() => onTabChange(tab.id)}
          className="flex flex-col items-center gap-0.5 min-w-[52px] py-1"
        >
          <tab.icon
            size={22}
            className={cn(active === tab.id ? 'text-brand' : 'text-gray-400')}
            strokeWidth={active === tab.id ? 2.5 : 1.8}
          />
          <span className={cn('text-[10px] font-medium', active === tab.id ? 'text-brand' : 'text-gray-400')}>
            {tab.label}
          </span>
        </button>
      ))}

      <button
        onClick={onCreatePress}
        className="flex items-center justify-center w-14 h-14 bg-brand rounded-full shadow-lg -mt-4 shrink-0"
      >
        <Plus size={28} className="text-white" strokeWidth={2.5} />
      </button>

      {tabsRight.map((tab) => {
        const count = tab.id === 'notifications' ? unread : 0;
        return (
          <button
            key={tab.id}
            onClick={() => onTabChange(tab.id)}
            className="flex flex-col items-center gap-0.5 min-w-[52px] py-1 relative"
          >
            <div className="relative">
              <tab.icon
                size={22}
                className={cn(active === tab.id ? 'text-brand' : 'text-gray-400')}
                strokeWidth={active === tab.id ? 2.5 : 1.8}
              />
              {count > 0 && (
                <span className="absolute -top-1.5 -right-1.5 min-w-[16px] h-4 bg-danger text-white text-[9px] font-bold rounded-full flex items-center justify-center px-0.5">
                  {count > 9 ? '9+' : count}
                </span>
              )}
            </div>
            <span className={cn('text-[10px] font-medium', active === tab.id ? 'text-brand' : 'text-gray-400')}>
              {tab.label}
            </span>
          </button>
        );
      })}
    </div>
  );
}
