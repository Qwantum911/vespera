import { useState, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { Pencil, Trash2, CheckCircle2, Clock, ChevronDown, ChevronUp, Check, X } from 'lucide-react';
import { useListings, useDeleteListing, useSellerBookings, useUpdateBookingStatus } from '@/lib/queries';
import { useAuthStore } from '@/store/auth';
import { getCategoryPlaceholder } from '@/lib/utils';
import { useToast } from '@/components/Toast';
import BottomSheet from '@/components/BottomSheet';
import { cn } from '@/lib/utils';
import type { BookingResponse } from '@/types/api';

interface MyListingsPanelProps {
  isOpen: boolean;
  onClose: () => void;
}

function loadSet(key: string): Set<string> {
  try { return new Set(JSON.parse(localStorage.getItem(key) ?? '[]')); } catch { return new Set(); }
}
function saveSet(key: string, set: Set<string>) {
  localStorage.setItem(key, JSON.stringify([...set]));
}

export default function MyListingsPanel({ isOpen, onClose }: MyListingsPanelProps) {
  const navigate = useNavigate();
  const { showToast } = useToast();
  const { userId } = useAuthStore();
  const { data: allListings } = useListings();
  const deleteMutation = useDeleteListing();
  const { data: sellerBookings = [] } = useSellerBookings();
  const updateStatus = useUpdateBookingStatus();
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [expandedBookings, setExpandedBookings] = useState<string | null>(null);

  const givenKey = `vespera-given-${userId ?? 'anon'}`;
  const reservedKey = `vespera-reserved-${userId ?? 'anon'}`;

  const [givenIds, setGivenIds] = useState<Set<string>>(() => loadSet(givenKey));
  const [reservedIds, setReservedIds] = useState<Set<string>>(() => loadSet(reservedKey));

  const myListings = allListings?.filter((l) => l.user_id === userId) ?? [];

  const toggleGiven = (id: string) => {
    setGivenIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) { next.delete(id); showToast('Статус «Отдал» снят'); }
      else { next.add(id); showToast('Помечено как отданное'); }
      saveSet(givenKey, next);
      return next;
    });
  };

  const toggleReserved = (id: string) => {
    setReservedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) { next.delete(id); showToast('Бронь снята'); }
      else { next.add(id); showToast('Помечено как забронированное'); }
      saveSet(reservedKey, next);
      return next;
    });
  };

  const openBookings = useCallback((listingId: string) => {
    setExpandedBookings((prev) => prev === listingId ? null : listingId);
  }, []);

  const handleApprove = async (booking: BookingResponse) => {
    try {
      await updateStatus.mutateAsync({ id: booking.id, status: 'approved' });
      showToast('Бронь подтверждена');
    } catch {
      showToast('Ошибка', 'error');
    }
  };

  const handleDecline = async (booking: BookingResponse) => {
    try {
      await updateStatus.mutateAsync({ id: booking.id, status: 'declined' });
      showToast('Заявка отклонена');
    } catch {
      showToast('Ошибка', 'error');
    }
  };

  const handleDelete = async (id: string) => {
    try {
      await deleteMutation.mutateAsync(id);
      showToast('Объявление удалено');
    } catch {
      showToast('Не удалось удалить', 'error');
    }
    setConfirmId(null);
  };

  return (
    <BottomSheet isOpen={isOpen} onClose={onClose} title="Мои объявления" fullHeight>
      {myListings.length === 0 ? (
        <div className="flex flex-col items-center justify-center py-12 text-center px-6">
          <span className="text-4xl mb-3">📋</span>
          <p className="text-sm text-gray-500">У вас пока нет объявлений</p>
          <button
            onClick={() => { onClose(); navigate('/listings/new'); }}
            className="mt-4 px-5 py-2.5 bg-primary text-white rounded-xl text-sm font-medium"
          >
            Создать объявление
          </button>
        </div>
      ) : (
        <div className="px-4 pb-4 space-y-3">
          {myListings.map((listing) => {
            const photo = listing.photos?.[0] ?? getCategoryPlaceholder(listing.category);
            const isGiven = givenIds.has(listing.id);
            const isReserved = reservedIds.has(listing.id);
            const allBookings = sellerBookings.filter((b) => b.listing_id === listing.id);
            const pendingBookings = allBookings.filter((b) => b.status === 'pending');
            const approvedBookings = allBookings.filter((b) => b.status === 'approved');
            const hasActiveBookings = pendingBookings.length > 0 || approvedBookings.length > 0;
            const isExpanded = expandedBookings === listing.id;
            const shownBookings = allBookings;

            return (
              <div key={listing.id} className={cn('bg-white rounded-2xl shadow-card overflow-hidden', isGiven && 'opacity-60')}>
                {/* Card header */}
                <button
                  className="w-full flex items-center gap-3 p-3 text-left"
                  onClick={() => { onClose(); navigate(`/listings/${listing.id}`); }}
                >
                  <div className="w-14 h-14 rounded-xl overflow-hidden bg-gray-100 shrink-0 relative">
                    <img src={photo} alt={listing.title} className="w-full h-full object-cover"
                      onError={(e) => { (e.target as HTMLImageElement).src = getCategoryPlaceholder(listing.category); }} />
                    {isGiven && (
                      <div className="absolute inset-0 bg-green-500/70 flex items-center justify-center">
                        <CheckCircle2 size={22} className="text-white" />
                      </div>
                    )}
                    {!isGiven && isReserved && (
                      <div className="absolute inset-0 bg-orange-400/70 flex items-center justify-center">
                        <Clock size={22} className="text-white" />
                      </div>
                    )}
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-semibold text-brand line-clamp-2 leading-snug">{listing.title}</p>
                    {isGiven && <span className="text-xs text-green-600 font-medium">Отдано</span>}
                    {!isGiven && isReserved && <span className="text-xs text-orange-500 font-medium">Забронировано</span>}
                  </div>
                </button>

                {/* Booking requests badge */}
                {hasActiveBookings && (
                  <button
                    onClick={(e) => { e.stopPropagation(); openBookings(listing.id); }}
                    className={cn(
                      'mx-3 mb-2 w-[calc(100%-1.5rem)] flex items-center justify-between px-3 py-2 rounded-xl text-xs font-medium',
                      pendingBookings.length > 0
                        ? 'bg-blue-50 border border-blue-200 text-blue-700'
                        : 'bg-green-50 border border-green-200 text-green-700'
                    )}
                  >
                    {pendingBookings.length > 0
                      ? <span>🔔 {pendingBookings.length} заявк{pendingBookings.length === 1 ? 'а' : pendingBookings.length < 5 ? 'и' : ''} на бронь</span>
                      : <span>✅ Забронировано: {approvedBookings.map((b) => b.buyer_phone).join(', ')}</span>
                    }
                    {isExpanded ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
                  </button>
                )}

                {/* Expanded booking requests */}
                {isExpanded && shownBookings.length > 0 && (
                  <div className="mx-3 mb-2 space-y-2">
                    {shownBookings.map((b) => (
                      <div key={b.id} className={cn('rounded-xl border p-3 text-xs',
                        b.status === 'pending' && 'border-blue-200 bg-blue-50',
                        b.status === 'approved' && 'border-green-200 bg-green-50',
                        b.status === 'declined' && 'border-gray-200 bg-gray-50',
                      )}>
                        <div className="flex items-center justify-between mb-1">
                          <span className="font-semibold text-brand">{b.buyer_phone}</span>
                          {b.status === 'approved' && <span className="text-green-600 font-medium">✓ Принято</span>}
                          {b.status === 'declined' && <span className="text-gray-400">Отклонено</span>}
                        </div>
                        {b.message && <p className="text-gray-600 mb-2">«{b.message}»</p>}
                        {b.status === 'pending' && (
                          <div className="flex gap-2">
                            <button
                              onClick={() => handleApprove(b)}
                              disabled={updateStatus.isPending}
                              className="flex-1 flex items-center justify-center gap-1 py-1.5 bg-green-500 text-white rounded-lg font-medium disabled:opacity-60"
                            >
                              <Check size={12} /> Принять
                            </button>
                            <button
                              onClick={() => handleDecline(b)}
                              disabled={updateStatus.isPending}
                              className="flex-1 flex items-center justify-center gap-1 py-1.5 border border-gray-300 text-gray-600 rounded-lg font-medium disabled:opacity-60"
                            >
                              <X size={12} /> Отклонить
                            </button>
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}

                {/* Action buttons */}
                <div className="flex gap-2 px-3 pb-3">
                  <button
                    onClick={() => { onClose(); navigate(`/listings/${listing.id}/edit`); }}
                    className="flex-1 flex items-center justify-center gap-1 py-2 rounded-xl border border-gray-200 text-xs text-gray-600 font-medium hover:bg-gray-50 transition"
                  >
                    <Pencil size={12} /> Редакт.
                  </button>
                  <button
                    onClick={() => toggleGiven(listing.id)}
                    className={cn('flex-1 flex items-center justify-center gap-1 py-2 rounded-xl border text-xs font-medium transition',
                      isGiven ? 'bg-green-50 border-green-200 text-green-600' : 'border-gray-200 text-gray-600 hover:bg-gray-50')}
                  >
                    <CheckCircle2 size={12} /> {isGiven ? 'Отдано' : 'Отдал'}
                  </button>
                  <button
                    onClick={() => toggleReserved(listing.id)}
                    className={cn('flex-1 flex items-center justify-center gap-1 py-2 rounded-xl border text-xs font-medium transition',
                      isReserved ? 'bg-orange-50 border-orange-200 text-orange-500' : 'border-gray-200 text-gray-600 hover:bg-gray-50')}
                  >
                    <Clock size={12} /> {isReserved ? 'Бронь' : 'Забронир.'}
                  </button>
                  <button
                    onClick={() => setConfirmId(listing.id)}
                    className="flex-1 flex items-center justify-center gap-1 py-2 rounded-xl bg-danger-light border border-danger/20 text-xs text-danger font-medium hover:bg-red-100 transition"
                  >
                    <Trash2 size={12} /> Удалить
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {confirmId && (
        <div className="absolute inset-0 z-10 flex items-end justify-center bg-black/30 rounded-t-3xl">
          <div className="bg-white rounded-t-3xl w-full p-6 shadow-2xl">
            <h3 className="text-lg font-bold text-brand mb-2">Удалить объявление?</h3>
            <p className="text-sm text-gray-500 mb-5">Это действие нельзя отменить.</p>
            <div className="flex gap-3">
              <button onClick={() => setConfirmId(null)} className="flex-1 py-3 border border-gray-200 rounded-2xl text-sm font-medium text-gray-700">Отмена</button>
              <button onClick={() => handleDelete(confirmId)} disabled={deleteMutation.isPending} className="flex-1 py-3 bg-danger text-white rounded-2xl text-sm font-medium disabled:opacity-60">
                {deleteMutation.isPending ? 'Удаление...' : 'Удалить'}
              </button>
            </div>
          </div>
        </div>
      )}
    </BottomSheet>
  );
}
