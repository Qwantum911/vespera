import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Settings, Headphones, LogOut, Pencil, Check, X, Camera } from 'lucide-react';
import { useListings, useProfile, useUpdateProfile } from '@/lib/queries';
import { useAuthStore } from '@/store/auth';
import { useQueryClient } from '@tanstack/react-query';
import { getCategoryPlaceholder } from '@/lib/utils';
import BottomSheet from '@/components/BottomSheet';
import MyListingsPanel from './MyListingsPanel';
import { useToast } from '@/components/Toast';

interface ProfilePanelProps {
  isOpen: boolean;
  onClose: () => void;
}

const FALLBACK_AVATAR =
  `data:image/svg+xml,${encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200"><rect width="200" height="200" fill="#e5e7eb"/><circle cx="100" cy="80" r="36" fill="#9ca3af"/><ellipse cx="100" cy="160" rx="60" ry="40" fill="#9ca3af"/></svg>')}`;

export default function ProfilePanel({ isOpen, onClose }: ProfilePanelProps) {
  const navigate = useNavigate();
  const { showToast } = useToast();
  const { userId, clear } = useAuthStore();
  const qc = useQueryClient();
  const [showMyListings, setShowMyListings] = useState(false);
  const [editing, setEditing] = useState(false);
  const [editName, setEditName] = useState('');
  const [editAvatar, setEditAvatar] = useState('');
  const avatarFileRef = useRef<HTMLInputElement>(null);

  const { data: profile, isLoading: profileLoading } = useProfile();
  const updateProfile = useUpdateProfile();
  const { data: allListings } = useListings();
  const myListings = allListings?.filter((l) => l.user_id === userId) ?? [];

  const currentAvatar = profile?.avatar || FALLBACK_AVATAR;
  const currentName = profile?.name || 'Мой профиль';

  const startEdit = () => {
    setEditName(profile?.name ?? '');
    setEditAvatar(profile?.avatar ?? '');
    setEditing(true);
  };

  const saveEdit = async () => {
    try {
      await updateProfile.mutateAsync({
        name: editName.trim(),
        avatar: editAvatar.trim() || currentAvatar,
      });
      setEditing(false);
      showToast('Профиль обновлён');
    } catch {
      showToast('Не удалось сохранить профиль', 'error');
    }
  };

  const handleAvatarFile = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const objectUrl = URL.createObjectURL(file);
    const img = new window.Image();
    img.onload = () => {
      const MAX = 400;
      const ratio = Math.min(MAX / img.width, MAX / img.height, 1);
      const canvas = document.createElement('canvas');
      canvas.width = Math.round(img.width * ratio);
      canvas.height = Math.round(img.height * ratio);
      canvas.getContext('2d')!.drawImage(img, 0, 0, canvas.width, canvas.height);
      setEditAvatar(canvas.toDataURL('image/jpeg', 0.85));
      URL.revokeObjectURL(objectUrl);
    };
    img.src = objectUrl;
    e.target.value = '';
  };

  const handleLogout = () => {
    clear();
    qc.clear();
    navigate('/login', { replace: true });
    onClose();
  };

  return (
    <>
      <BottomSheet isOpen={isOpen} onClose={onClose} title="Профиль">
        <div className="px-5 pb-6">
          {/* Avatar + info */}
          <div className="flex flex-col items-center pt-2 pb-5">
            <div className="relative mb-3">
              <div className="w-20 h-20 rounded-full bg-gray-200 overflow-hidden">
                {profileLoading ? (
                  <div className="w-full h-full bg-gray-200 animate-pulse" />
                ) : (
                  <img
                    src={editing ? (editAvatar || FALLBACK_AVATAR) : currentAvatar}
                    alt="avatar"
                    className="w-full h-full object-cover"
                    onError={(e) => {
                      const img = e.target as HTMLImageElement;
                      if (img.src !== FALLBACK_AVATAR) img.src = FALLBACK_AVATAR;
                    }}
                  />
                )}
              </div>
              {editing && (
                <>
                  <input
                    ref={avatarFileRef}
                    type="file"
                    accept="image/*"
                    className="hidden"
                    onChange={handleAvatarFile}
                  />
                  <button
                    onClick={() => avatarFileRef.current?.click()}
                    className="absolute bottom-0 right-0 w-7 h-7 bg-primary rounded-full flex items-center justify-center shadow"
                  >
                    <Camera size={13} className="text-white" />
                  </button>
                </>
              )}
            </div>

            {editing ? (
              <div className="w-full space-y-2">
                <input
                  value={editName}
                  onChange={(e) => setEditName(e.target.value)}
                  placeholder="Ваше имя"
                  maxLength={40}
                  className="w-full text-center px-3 py-2 bg-gray-50 border border-gray-200 rounded-xl text-sm text-brand focus:outline-none focus:border-primary"
                />
                <input
                  value={editAvatar}
                  onChange={(e) => setEditAvatar(e.target.value)}
                  placeholder="URL аватара (или загрузите выше)"
                  className="w-full text-center px-3 py-2 bg-gray-50 border border-gray-200 rounded-xl text-xs text-gray-600 focus:outline-none focus:border-primary"
                />
                <div className="flex gap-2 pt-1">
                  <button
                    onClick={() => setEditing(false)}
                    className="flex-1 flex items-center justify-center gap-1.5 py-2 border border-gray-200 rounded-xl text-sm text-gray-600"
                  >
                    <X size={14} />
                    Отмена
                  </button>
                  <button
                    onClick={saveEdit}
                    disabled={updateProfile.isPending}
                    className="flex-1 flex items-center justify-center gap-1.5 py-2 bg-primary text-white rounded-xl text-sm font-medium disabled:opacity-60"
                  >
                    <Check size={14} />
                    {updateProfile.isPending ? 'Сохранение...' : 'Сохранить'}
                  </button>
                </div>
              </div>
            ) : (
              <>
                <div className="flex items-center gap-2">
                  <h2 className="text-lg font-bold text-brand">{currentName}</h2>
                  <button
                    onClick={startEdit}
                    className="w-7 h-7 rounded-full bg-gray-100 flex items-center justify-center text-gray-400 hover:bg-gray-200 transition"
                  >
                    <Pencil size={13} />
                  </button>
                </div>
                {profile?.phone && (
                  <p className="text-sm text-gray-500 mt-0.5">{profile.phone}</p>
                )}
                {profile?.role && (
                  <p className="text-xs text-gray-400 mt-0.5 capitalize">
                    {profile.role === 'master' ? 'Отдаёт вещи' : 'Забирает вещи'}
                  </p>
                )}
              </>
            )}
          </div>

          {/* Given / Received */}
          {!editing && (
            <div className="grid grid-cols-2 gap-3 mb-5">
              <div>
                <p className="text-xs font-semibold text-gray-500 mb-2">
                  Отдал ({myListings.length})
                </p>
                <div className="grid grid-cols-3 gap-1">
                  {myListings.slice(0, 3).map((l) => (
                    <div key={l.id} className="aspect-square rounded-xl overflow-hidden bg-gray-100">
                      <img
                        src={l.photos?.[0] ?? getCategoryPlaceholder(l.category)}
                        alt={l.title}
                        className="w-full h-full object-cover"
                        onError={(e) => {
                          (e.target as HTMLImageElement).src = getCategoryPlaceholder(l.category);
                        }}
                      />
                    </div>
                  ))}
                  {myListings.length === 0 && (
                    <div className="aspect-square rounded-xl bg-gray-100" />
                  )}
                </div>
              </div>
              <div>
                <p className="text-xs font-semibold text-gray-500 mb-2">Принял (0)</p>
                <div className="grid grid-cols-3 gap-1">
                  <div className="aspect-square rounded-xl bg-gray-100" />
                </div>
              </div>
            </div>
          )}

          {/* Menu items */}
          {!editing && (
            <div className="space-y-2 mb-5">
              <button
                onClick={() => setShowMyListings(true)}
                className="w-full flex items-center justify-between px-4 py-3.5 bg-gray-50 rounded-2xl"
              >
                <div className="flex items-center gap-3">
                  <div className="w-8 h-8 rounded-xl bg-gray-200 flex items-center justify-center">
                    <Settings size={16} className="text-gray-600" />
                  </div>
                  <span className="text-sm font-medium text-gray-700">
                    Управление объявлениями
                  </span>
                </div>
                <span className="text-gray-300 text-lg">›</span>
              </button>

              <button className="w-full flex items-center justify-between px-4 py-3.5 bg-gray-50 rounded-2xl">
                <div className="flex items-center gap-3">
                  <div className="w-8 h-8 rounded-xl bg-gray-200 flex items-center justify-center">
                    <Headphones size={16} className="text-gray-600" />
                  </div>
                  <span className="text-sm font-medium text-gray-700">
                    Обратиться в тех поддержку
                  </span>
                </div>
                <span className="text-gray-300 text-lg">›</span>
              </button>
            </div>
          )}

          {/* Logout */}
          {!editing && (
            <button
              onClick={handleLogout}
              className="w-full py-4 bg-danger text-white rounded-2xl font-semibold text-base flex items-center justify-center gap-2"
            >
              <LogOut size={18} />
              Выйти из аккаунта
            </button>
          )}
        </div>
      </BottomSheet>

      <MyListingsPanel
        isOpen={showMyListings}
        onClose={() => setShowMyListings(false)}
      />
    </>
  );
}
