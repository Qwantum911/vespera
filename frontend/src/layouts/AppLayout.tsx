import { useState, useEffect } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import StatusBar from '@/components/StatusBar';
import BottomNav, { type NavTab } from '@/components/BottomNav';
import ChatPanel from '@/pages/chat/ChatPanel';
import NotificationsPanel from '@/pages/notifications/NotificationsPanel';
import ProfilePanel from '@/pages/profile/ProfilePanel';

function getActiveTab(pathname: string): NavTab | null {
  if (pathname === '/' || pathname.startsWith('/listings')) return 'home';
  return null;
}

export default function AppLayout() {
  const navigate = useNavigate();
  const location = useLocation();
  const [openPanel, setOpenPanel] = useState<NavTab | null>(null);

  useEffect(() => {
    setOpenPanel(null);
  }, [location.pathname]);

  const activeTab = openPanel ?? getActiveTab(location.pathname) ?? 'home';

  const handleTabChange = (tab: NavTab) => {
    if (tab === 'home') {
      setOpenPanel(null);
      navigate('/');
    } else {
      setOpenPanel(tab);
    }
  };

  const handleCreate = () => {
    setOpenPanel(null);
    navigate('/listings/new');
  };

  const isFullScreen =
    location.pathname.startsWith('/listings/') ||
    location.pathname === '/listings/new';

  return (
    <div className="flex-1 flex flex-col overflow-hidden bg-white relative">
      {!isFullScreen && <StatusBar />}

      {/* Vespera header (only on home) */}
      {!isFullScreen && (
        <div className="shrink-0 bg-white">
          <div className="flex items-center justify-center py-2">
            <h1 className="font-serif text-2xl text-brand">Vespera</h1>
          </div>
        </div>
      )}

      <div className="flex-1 flex flex-col overflow-hidden relative">
        <Outlet />

        {/* Overlays */}
        <ChatPanel
          isOpen={openPanel === 'chat'}
          onClose={() => setOpenPanel(null)}
        />
        <NotificationsPanel
          isOpen={openPanel === 'notifications'}
          onClose={() => setOpenPanel(null)}
        />
        <ProfilePanel
          isOpen={openPanel === 'profile'}
          onClose={() => setOpenPanel(null)}
        />
      </div>

      {!isFullScreen && (
        <BottomNav
          active={activeTab}
          onTabChange={handleTabChange}
          onCreatePress={handleCreate}
        />
      )}
    </div>
  );
}
