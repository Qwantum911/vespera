import { useEffect } from 'react';
import { BrowserRouter, Routes, Route, Navigate, useNavigate, useLocation } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useAuthStore } from '@/store/auth';
import { ToastProvider } from '@/components/Toast';

import AuthLayout from '@/layouts/AuthLayout';
import AppLayout from '@/layouts/AppLayout';

import LoginPage from '@/pages/auth/LoginPage';
import RegisterPage from '@/pages/auth/RegisterPage';
import HomePage from '@/pages/home/HomePage';
import ListingDetailPage from '@/pages/listing/ListingDetailPage';
import ListingFormPage from '@/pages/listing/ListingFormPage';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      staleTime: 30_000,
    },
  },
});

function AuthGuard({ children }: { children: React.ReactNode }) {
  const { token, isLoaded } = useAuthStore();
  const navigate = useNavigate();
  const location = useLocation();

  useEffect(() => {
    if (!isLoaded) return;
    if (!token) {
      navigate('/login', { replace: true, state: { from: location } });
    }
  }, [token, isLoaded, navigate, location]);

  if (!isLoaded) {
    return (
      <div className="flex-1 flex items-center justify-center bg-white">
        <div className="text-center">
          <h1 className="font-serif text-4xl text-brand mb-2">Vespera</h1>
          <div className="w-6 h-6 border-2 border-brand border-t-transparent rounded-full animate-spin mx-auto mt-4" />
        </div>
      </div>
    );
  }

  if (!token) return null;

  return <>{children}</>;
}

function GuestGuard({ children }: { children: React.ReactNode }) {
  const { token, isLoaded } = useAuthStore();
  const navigate = useNavigate();

  useEffect(() => {
    if (!isLoaded) return;
    if (token) navigate('/', { replace: true });
  }, [token, isLoaded, navigate]);

  if (!isLoaded) {
    return (
      <div className="flex-1 flex items-center justify-center bg-surface">
        <h1 className="font-serif text-4xl text-brand">Vespera</h1>
      </div>
    );
  }

  if (token) return null;

  return <>{children}</>;
}

function AppRoutes() {
  return (
    <Routes>
      {/* Auth routes */}
      <Route
        element={
          <GuestGuard>
            <AuthLayout />
          </GuestGuard>
        }
      >
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
      </Route>

      {/* App routes */}
      <Route
        element={
          <AuthGuard>
            <AppLayout />
          </AuthGuard>
        }
      >
        <Route path="/" element={<HomePage />} />
        <Route path="/listings/new" element={<ListingFormPage mode="create" />} />
        <Route path="/listings/:id" element={<ListingDetailPage />} />
        <Route path="/listings/:id/edit" element={<ListingFormPage mode="edit" />} />
      </Route>

      {/* Fallback */}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <ToastProvider>
          {/* Phone shell wrapper */}
          <div
            style={{
              height: '100dvh',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <div className="phone-shell">
              <AppRoutes />
            </div>
          </div>
        </ToastProvider>
      </BrowserRouter>
    </QueryClientProvider>
  );
}
