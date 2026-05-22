import { Outlet } from 'react-router-dom';
import StatusBar from '@/components/StatusBar';

export default function AuthLayout() {
  return (
    <div className="flex-1 flex flex-col overflow-hidden bg-surface">
      <StatusBar />
      <Outlet />
    </div>
  );
}
