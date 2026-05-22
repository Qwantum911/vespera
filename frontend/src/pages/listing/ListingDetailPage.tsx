import { useState, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { ArrowLeft, MapPin, Pencil, Trash2, ChevronLeft, ChevronRight, MessageCircle, CalendarCheck } from 'lucide-react';
import { useListing, useDeleteListing, useBuyerBookingForListing, useCreateBooking, useSendMessage } from '@/lib/queries';
import { useAuthStore } from '@/store/auth';
import { getCategoryPlaceholder, timeAgo } from '@/lib/utils';
import { CATEGORY_LABELS } from '@/types/api';
import { useToast } from '@/components/Toast';
import StatusBar from '@/components/StatusBar';

export default function ListingDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { showToast } = useToast();
  const { userId } = useAuthStore();
  const [photoIdx, setPhotoIdx] = useState(0);
  const [showFullDesc, setShowFullDesc] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);

  // Touch swipe state
  const touchStartX = useRef<number | null>(null);

  // Contact seller sheet
  const [showContactSheet, setShowContactSheet] = useState(false);
  const [contactMessage, setContactMessage] = useState('Здравствуйте! Ещё актуально?');
  const [messageSent, setMessageSent] = useState(false);

  // Booking sheet
  const [showBookingSheet, setShowBookingSheet] = useState(false);
  const [bookingMessage, setBookingMessage] = useState('Хочу забрать этот товар');

  const { data: listing, isLoading, isError } = useListing(id!);
  const deleteMutation = useDeleteListing();
  const { data: currentBooking } = useBuyerBookingForListing(id ?? '');
  const createBooking = useCreateBooking();
  const sendMessage = useSendMessage();

  const isOwner = listing?.user_id === userId;

  const handleDelete = async () => {
    if (!listing) return;
    try {
      await deleteMutation.mutateAsync(listing.id);
      showToast('Объявление удалено');
      navigate('/', { replace: true });
    } catch {
      showToast('Не удалось удалить', 'error');
    }
    setConfirmDelete(false);
  };

  const handleSendMessage = async () => {
    if (!listing || !userId) return;
    try {
      await sendMessage.mutateAsync({ listing_id: listing.id, message: contactMessage });
      setMessageSent(true);
    } catch {
      showToast('Не удалось отправить сообщение', 'error');
    }
  };

  const handleBook = async () => {
    if (!listing || !userId) return;
    try {
      await createBooking.mutateAsync({ listing_id: listing.id, message: bookingMessage });
      setShowBookingSheet(false);
      showToast('Заявка на бронь отправлена продавцу');
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error;
      showToast(msg === 'you already have a booking for this listing' ? 'Вы уже оставили заявку' : 'Ошибка при бронировании', 'error');
    }
  };

  const photos =
    listing?.photos?.filter((p) => p.trim() !== '').length
      ? listing.photos
      : [getCategoryPlaceholder(listing?.category ?? 'другое')];

  if (isLoading) {
    return (
      <div className="flex-1 flex flex-col bg-white">
        <StatusBar />
        <div className="h-56 bg-gray-200 animate-pulse" />
        <div className="p-4 space-y-3 animate-pulse">
          <div className="h-5 bg-gray-200 rounded w-3/4" />
          <div className="h-4 bg-gray-100 rounded w-1/2" />
          <div className="h-4 bg-gray-100 rounded w-2/3" />
        </div>
      </div>
    );
  }

  if (isError || !listing) {
    return (
      <div className="flex-1 flex flex-col items-center justify-center bg-white">
        <p className="text-gray-500">Объявление не найдено</p>
        <button onClick={() => navigate(-1)} className="mt-4 text-primary text-sm">Назад</button>
      </div>
    );
  }

  return (
    <div className="flex-1 flex flex-col overflow-hidden bg-white">
      <StatusBar />

      {/* Photo gallery */}
      <div
        className="relative shrink-0 bg-gray-100"
        style={{ height: 220 }}
        onTouchStart={(e) => { touchStartX.current = e.touches[0].clientX; }}
        onTouchEnd={(e) => {
          if (touchStartX.current === null) return;
          const dx = e.changedTouches[0].clientX - touchStartX.current;
          if (Math.abs(dx) > 40) {
            if (dx < 0) setPhotoIdx((i) => Math.min(photos.length - 1, i + 1));
            else setPhotoIdx((i) => Math.max(0, i - 1));
          }
          touchStartX.current = null;
        }}
      >
        <img
          src={photos[photoIdx]}
          alt={listing.title}
          className="w-full h-full object-cover"
          onError={(e) => {
            const img = e.target as HTMLImageElement;
            const fallback = getCategoryPlaceholder(listing.category);
            if (img.src !== fallback) img.src = fallback;
          }}
        />
        <button
          onClick={() => navigate(-1)}
          className="absolute top-3 left-3 w-9 h-9 bg-white/90 backdrop-blur rounded-full flex items-center justify-center shadow"
        >
          <ArrowLeft size={18} className="text-brand" />
        </button>
        {photos.length > 1 && (
          <>
            <button
              onClick={() => setPhotoIdx((i) => Math.max(0, i - 1))}
              disabled={photoIdx === 0}
              className="absolute left-3 top-1/2 -translate-y-1/2 w-8 h-8 bg-white/80 rounded-full flex items-center justify-center disabled:opacity-30"
            >
              <ChevronLeft size={16} />
            </button>
            <button
              onClick={() => setPhotoIdx((i) => Math.min(photos.length - 1, i + 1))}
              disabled={photoIdx === photos.length - 1}
              className="absolute right-3 top-1/2 -translate-y-1/2 w-8 h-8 bg-white/80 rounded-full flex items-center justify-center disabled:opacity-30"
            >
              <ChevronRight size={16} />
            </button>
            <div className="absolute bottom-3 left-1/2 -translate-x-1/2 flex gap-1">
              {photos.map((_, i) => (
                <div key={i} className={`w-1.5 h-1.5 rounded-full ${i === photoIdx ? 'bg-white' : 'bg-white/50'}`} />
              ))}
            </div>
          </>
        )}
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto scrollbar-hide">
        <div className="p-4">
          <span className="inline-block text-xs font-medium text-primary bg-primary/10 px-2.5 py-1 rounded-full mb-2">
            {(CATEGORY_LABELS as Record<string, string>)[listing.category] ?? listing.category}
          </span>
          <h1 className="text-xl font-bold text-brand leading-snug">{listing.title}</h1>
          <div className="flex items-center gap-1.5 mt-2 text-gray-500 text-sm">
            <MapPin size={14} />
            <span>{listing.city}, {listing.district}</span>
          </div>
          <p className="text-xs text-gray-400 mt-1">Опубликовано: {timeAgo(listing.created_at)}</p>

          <div className="mt-4">
            <h3 className="text-sm font-semibold text-brand mb-1.5">Описание</h3>
            <p className={`text-sm text-gray-600 leading-relaxed ${!showFullDesc ? 'line-clamp-5' : ''}`}>
              {listing.description}
            </p>
            {listing.description.length > 200 && (
              <button onClick={() => setShowFullDesc((v) => !v)} className="text-primary text-xs font-medium mt-1">
                {showFullDesc ? 'Свернуть' : 'Читать полностью'}
              </button>
            )}
          </div>

          {/* Owner actions */}
          {isOwner && (
            <div className="mt-6 flex gap-3">
              <button
                onClick={() => navigate(`/listings/${listing.id}/edit`)}
                className="flex-1 flex items-center justify-center gap-2 py-3 border border-gray-200 rounded-2xl text-sm font-medium text-gray-700 hover:bg-gray-50 transition"
              >
                <Pencil size={15} />
                Редактировать
              </button>
              <button
                onClick={() => setConfirmDelete(true)}
                className="flex-1 flex items-center justify-center gap-2 py-3 bg-danger-light border border-danger/20 rounded-2xl text-sm font-medium text-danger transition hover:bg-red-100"
              >
                <Trash2 size={15} />
                Удалить
              </button>
            </div>
          )}

          {/* Buyer actions */}
          {!isOwner && (
            <div className="mt-6 space-y-3">
              {/* Booking status or button */}
              {currentBooking ? (
                <div className={`w-full py-3.5 rounded-2xl flex items-center justify-center gap-2 text-sm font-medium ${
                  currentBooking.status === 'pending' ? 'bg-orange-50 text-orange-600 border border-orange-200' :
                  currentBooking.status === 'approved' ? 'bg-green-50 text-green-600 border border-green-200' :
                  'bg-gray-50 text-gray-500 border border-gray-200'
                }`}>
                  <CalendarCheck size={16} />
                  {currentBooking.status === 'pending' && 'Заявка отправлена, ожидайте'}
                  {currentBooking.status === 'approved' && 'Бронь подтверждена!'}
                  {currentBooking.status === 'declined' && 'Продавец отклонил заявку'}
                </div>
              ) : (
                <button
                  onClick={() => { setBookingMessage('Хочу забрать этот товар'); setShowBookingSheet(true); }}
                  className="w-full flex items-center justify-center gap-2 py-4 bg-brand text-white rounded-2xl font-semibold text-base"
                >
                  <CalendarCheck size={20} />
                  Забронировать
                </button>
              )}

              <button
                onClick={() => { setMessageSent(false); setContactMessage('Здравствуйте! Ещё актуально?'); setShowContactSheet(true); }}
                className="w-full flex items-center justify-center gap-2 py-3.5 border border-gray-200 rounded-2xl text-sm font-medium text-gray-700"
              >
                <MessageCircle size={16} />
                Написать продавцу
              </button>
            </div>
          )}

          <div className="h-4" />
        </div>
      </div>

      {/* Contact seller sheet */}
      {showContactSheet && (
        <div className="absolute inset-0 z-50 flex flex-col justify-end">
          <div className="absolute inset-0 overlay-backdrop" onClick={() => setShowContactSheet(false)} />
          <div className="relative bg-white rounded-t-3xl shadow-sheet px-5 pt-4 pb-8">
            <div className="w-10 h-1 bg-gray-200 rounded-full mx-auto mb-4" />
            {messageSent ? (
              <div className="flex flex-col items-center py-6 text-center">
                <div className="w-14 h-14 rounded-full bg-green-100 flex items-center justify-center mb-3">
                  <MessageCircle size={26} className="text-green-500" />
                </div>
                <p className="text-base font-bold text-brand mb-1">Сообщение отправлено!</p>
                <p className="text-sm text-gray-500">Продавец скоро ответит вам в чате</p>
                <button onClick={() => setShowContactSheet(false)} className="mt-5 px-8 py-3 bg-primary text-white rounded-2xl text-sm font-medium">
                  Закрыть
                </button>
              </div>
            ) : (
              <>
                <h3 className="text-base font-bold text-brand mb-1">Написать продавцу</h3>
                <p className="text-xs text-gray-400 mb-3">{listing.title}</p>
                <textarea
                  value={contactMessage}
                  onChange={(e) => setContactMessage(e.target.value)}
                  rows={3}
                  className="w-full px-4 py-3 bg-gray-50 border border-gray-200 rounded-2xl text-sm text-gray-700 resize-none focus:outline-none focus:border-primary"
                />
                <button
                  onClick={handleSendMessage}
                  disabled={!contactMessage.trim() || sendMessage.isPending}
                  className="mt-3 w-full py-4 bg-primary text-white rounded-2xl font-semibold text-base disabled:opacity-50"
                >
                  {sendMessage.isPending ? 'Отправка...' : 'Отправить'}
                </button>
              </>
            )}
          </div>
        </div>
      )}

      {/* Booking sheet */}
      {showBookingSheet && (
        <div className="absolute inset-0 z-50 flex flex-col justify-end">
          <div className="absolute inset-0 overlay-backdrop" onClick={() => setShowBookingSheet(false)} />
          <div className="relative bg-white rounded-t-3xl shadow-sheet px-5 pt-4 pb-8">
            <div className="w-10 h-1 bg-gray-200 rounded-full mx-auto mb-4" />
            <h3 className="text-base font-bold text-brand mb-1">Забронировать товар</h3>
            <p className="text-xs text-gray-400 mb-3">{listing.title}</p>
            <textarea
              value={bookingMessage}
              onChange={(e) => setBookingMessage(e.target.value)}
              rows={3}
              placeholder="Напишите, когда сможете забрать..."
              className="w-full px-4 py-3 bg-gray-50 border border-gray-200 rounded-2xl text-sm text-gray-700 resize-none focus:outline-none focus:border-primary"
            />
            <p className="text-xs text-gray-400 mt-2">Продавец увидит вашу заявку и подтвердит бронь</p>
            <button
              onClick={handleBook}
              disabled={!bookingMessage.trim() || createBooking.isPending}
              className="mt-3 w-full py-4 bg-brand text-white rounded-2xl font-semibold text-base disabled:opacity-50"
            >
              {createBooking.isPending ? 'Отправка...' : 'Отправить заявку'}
            </button>
          </div>
        </div>
      )}

      {/* Delete confirm dialog */}
      {confirmDelete && (
        <div className="absolute inset-0 z-50 flex items-center justify-center">
          <div className="absolute inset-0 overlay-backdrop" onClick={() => setConfirmDelete(false)} />
          <div className="relative bg-white rounded-3xl mx-6 p-6 w-full shadow-2xl">
            <h3 className="text-lg font-bold text-brand mb-2">Удалить объявление?</h3>
            <p className="text-sm text-gray-500 mb-5">Это действие нельзя отменить.</p>
            <div className="flex gap-3">
              <button onClick={() => setConfirmDelete(false)} className="flex-1 py-3 border border-gray-200 rounded-2xl text-sm font-medium text-gray-700">
                Отмена
              </button>
              <button
                onClick={handleDelete}
                disabled={deleteMutation.isPending}
                className="flex-1 py-3 bg-danger text-white rounded-2xl text-sm font-medium disabled:opacity-60"
              >
                {deleteMutation.isPending ? 'Удаление...' : 'Удалить'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
