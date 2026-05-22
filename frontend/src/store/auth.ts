import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { Role, JWTPayload } from '@/types/api';

interface AuthState {
  token: string | null;
  role: Role | null;
  userId: string | null;
  phone: string | null;
  isLoaded: boolean;
  setAuth: (token: string) => void;
  clear: () => void;
}

function decodeJWT(token: string): JWTPayload | null {
  try {
    const payload = token.split('.')[1];
    const decoded = atob(payload.replace(/-/g, '+').replace(/_/g, '/'));
    return JSON.parse(decoded) as JWTPayload;
  } catch {
    return null;
  }
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: null,
      role: null,
      userId: null,
      phone: null,
      isLoaded: false,

      setAuth: (token: string) => {
        const payload = decodeJWT(token);
        set({
          token,
          role: payload?.role ?? null,
          userId: payload?.sub ?? null,
          phone: payload?.phone ?? null,
          isLoaded: true,
        });
      },

      clear: () => {
        set({ token: null, role: null, userId: null, phone: null });
      },
    }),
    {
      name: 'vespera-auth',
      onRehydrateStorage: () => (state) => {
        if (state) state.isLoaded = true;
      },
    }
  )
);
