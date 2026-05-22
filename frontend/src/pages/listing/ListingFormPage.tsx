import { useEffect, useRef, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Plus, X, ChevronDown, ImagePlus, Camera } from 'lucide-react';
import { listingSchema, type ListingForm } from '@/lib/schemas';
import { useCreateListing, useListing, useUpdateListing } from '@/lib/queries';
import { useAuthStore } from '@/store/auth';
import { getApiError } from '@/api/client';
import { CATEGORIES, CATEGORY_LABELS, UZBEKISTAN_CITIES, TASHKENT_DISTRICTS } from '@/types/api';
import { useToast } from '@/components/Toast';
import StatusBar from '@/components/StatusBar';
import { cn } from '@/lib/utils';

interface Props {
  mode: 'create' | 'edit';
}

export default function ListingFormPage({ mode }: Props) {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { showToast } = useToast();
  const { userId } = useAuthStore();
  const [serverError, setServerError] = useState('');
  const [showCategorySheet, setShowCategorySheet] = useState(false);
  const [photoInput, setPhotoInput] = useState('');
  const photoInputRef = useRef<HTMLInputElement>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const objectUrl = URL.createObjectURL(file);
    const img = new window.Image();
    img.onload = () => {
      const MAX = 1200;
      const ratio = Math.min(MAX / img.width, MAX / img.height, 1);
      const canvas = document.createElement('canvas');
      canvas.width = Math.round(img.width * ratio);
      canvas.height = Math.round(img.height * ratio);
      canvas.getContext('2d')!.drawImage(img, 0, 0, canvas.width, canvas.height);
      const dataUrl = canvas.toDataURL('image/jpeg', 0.82);
      setValue('photos', [...photos, dataUrl]);
      URL.revokeObjectURL(objectUrl);
    };
    img.src = objectUrl;
    e.target.value = '';
  };

  const { data: existing } = useListing(mode === 'edit' ? (id ?? '') : '');
  const createMutation = useCreateListing();
  const updateMutation = useUpdateListing(id ?? '');

  const isPending = createMutation.isPending || updateMutation.isPending;

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    reset,
    formState: { errors },
  } = useForm<ListingForm>({
    resolver: zodResolver(listingSchema),
    defaultValues: {
      title: '',
      description: '',
      city: 'Ташкент',
      district: '',
      photos: [],
    },
  });

  useEffect(() => {
    if (mode === 'edit' && existing) {
      if (existing.user_id !== userId) {
        showToast('Нет доступа', 'error');
        navigate(-1);
        return;
      }
      reset({
        title: existing.title,
        description: existing.description,
        category: existing.category as ListingForm['category'],
        city: existing.city,
        district: existing.district,
        photos: existing.photos,
      });
    }
  }, [existing, mode, userId, reset, navigate, showToast]);

  const photos = watch('photos') ?? [];
  const selectedCategory = watch('category');

  const addPhoto = () => {
    const url = photoInput.trim();
    if (!url) return;
    setValue('photos', [...photos, url]);
    setPhotoInput('');
  };

  const removePhoto = (idx: number) => {
    setValue(
      'photos',
      photos.filter((_, i) => i !== idx)
    );
  };

  const onSubmit = async (data: ListingForm) => {
    setServerError('');
    try {
      if (mode === 'create') {
        const created = await createMutation.mutateAsync(data);
        showToast('Объявление опубликовано!');
        navigate(`/listings/${created.id}`, { replace: true });
      } else {
        await updateMutation.mutateAsync(data);
        showToast('Объявление обновлено!');
        navigate(`/listings/${id}`, { replace: true });
      }
    } catch (err) {
      setServerError(getApiError(err));
    }
  };

  return (
    <div className="flex-1 flex flex-col overflow-hidden bg-white">
      <StatusBar />

      {/* Header */}
      <div className="flex items-center px-4 py-3 border-b border-gray-100 shrink-0">
        <button onClick={() => navigate(-1)} className="text-primary text-sm font-medium">
          Отмена
        </button>
        <h1 className="flex-1 text-center text-base font-bold text-brand">
          {mode === 'create' ? 'Новое объявление' : 'Редактировать'}
        </h1>
        <div className="w-12" />
      </div>

      <div className="flex-1 overflow-y-auto scrollbar-hide">
        <form onSubmit={handleSubmit(onSubmit)} className="p-4 space-y-5">
          {/* Photos */}
          <div>
            <div className="flex gap-2 overflow-x-auto scrollbar-hide pb-1">
              {photos.map((photo, idx) => (
                <div key={idx} className="relative shrink-0 w-20 h-20 rounded-xl overflow-hidden bg-gray-100">
                  <img
                    src={photo}
                    alt={`photo ${idx + 1}`}
                    className="w-full h-full object-cover"
                    onError={(e) => {
                      (e.target as HTMLImageElement).style.display = 'none';
                    }}
                  />
                  <button
                    type="button"
                    onClick={() => removePhoto(idx)}
                    className="absolute top-1 right-1 w-5 h-5 bg-black/60 rounded-full flex items-center justify-center"
                  >
                    <X size={10} className="text-white" />
                  </button>
                </div>
              ))}
              {photos.length < 6 && (
                <button
                  type="button"
                  onClick={() => photoInputRef.current?.focus()}
                  className="shrink-0 w-20 h-20 rounded-xl border-2 border-dashed border-gray-200 flex flex-col items-center justify-center text-gray-400 gap-1 hover:border-primary hover:text-primary transition-colors"
                >
                  <ImagePlus size={20} />
                  <span className="text-[10px]">Фото</span>
                </button>
              )}
            </div>
            {photos.length < 6 && (
              <div className="mt-2 space-y-2">
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/*"
                  className="hidden"
                  onChange={handleFileChange}
                />
                <button
                  type="button"
                  onClick={() => fileInputRef.current?.click()}
                  className="w-full flex items-center justify-center gap-2 py-2.5 bg-surface rounded-xl border border-dashed border-gray-300 text-xs text-gray-500 hover:border-primary hover:text-primary transition-colors"
                >
                  <Camera size={14} />
                  Загрузить с устройства
                </button>
                <div className="flex items-center gap-2 text-xs text-gray-400">
                  <div className="flex-1 h-px bg-gray-200" />
                  или
                  <div className="flex-1 h-px bg-gray-200" />
                </div>
                <div className="flex gap-2">
                  <input
                    ref={photoInputRef}
                    type="url"
                    value={photoInput}
                    onChange={(e) => setPhotoInput(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), addPhoto())}
                    placeholder="Вставьте URL фото..."
                    className="flex-1 px-3 py-2 bg-surface rounded-xl text-xs text-gray-700 placeholder-gray-400 border border-gray-200 focus:outline-none focus:border-primary"
                  />
                  <button
                    type="button"
                    onClick={addPhoto}
                    className="w-9 h-9 bg-primary rounded-xl flex items-center justify-center shrink-0"
                  >
                    <Plus size={16} className="text-white" />
                  </button>
                </div>
              </div>
            )}
          </div>

          {/* Title */}
          <div>
            <label className="text-xs font-medium text-gray-600 mb-1.5 block">Название</label>
            <input
              {...register('title')}
              placeholder="Белый комод IKEA"
              className="w-full px-4 py-3 bg-surface rounded-xl text-sm text-gray-800 placeholder-gray-400 border border-transparent focus:border-gray-300 focus:outline-none"
            />
            {errors.title && (
              <p className="text-danger text-xs mt-1">{errors.title.message}</p>
            )}
          </div>

          {/* Description */}
          <div>
            <label className="text-xs font-medium text-gray-600 mb-1.5 block">Описание</label>
            <textarea
              {...register('description')}
              placeholder="Опишите товар: состояние, материал, размеры..."
              rows={4}
              className="w-full px-4 py-3 bg-surface rounded-xl text-sm text-gray-800 placeholder-gray-400 border border-transparent focus:border-gray-300 focus:outline-none resize-none"
            />
            {errors.description && (
              <p className="text-danger text-xs mt-1">{errors.description.message}</p>
            )}
          </div>

          {/* Location */}
          <div>
            <label className="text-xs font-medium text-gray-600 mb-1.5 block">
              Местоположение
            </label>
            <div className="bg-surface rounded-xl px-4 py-3">
              <select
                {...register('city')}
                className="w-full bg-transparent text-sm text-gray-700 focus:outline-none mb-2"
              >
                {UZBEKISTAN_CITIES.map((city) => (
                  <option key={city} value={city}>
                    {city}
                  </option>
                ))}
              </select>
              <div className="h-px bg-gray-200 mb-2" />
              <select
                {...register('district')}
                className="w-full bg-transparent text-sm text-gray-500 focus:outline-none"
              >
                <option value="">Выберите район</option>
                {TASHKENT_DISTRICTS.map((d) => (
                  <option key={d} value={d}>
                    {d}
                  </option>
                ))}
              </select>
            </div>
            {(errors.city || errors.district) && (
              <p className="text-danger text-xs mt-1">
                {errors.city?.message ?? errors.district?.message}
              </p>
            )}
          </div>

          {/* Category */}
          <div>
            <label className="text-xs font-medium text-gray-600 mb-1.5 block">Категория</label>
            <button
              type="button"
              onClick={() => setShowCategorySheet(true)}
              className="w-full flex items-center justify-between px-4 py-3 bg-surface rounded-xl text-sm"
            >
              <span className={selectedCategory ? 'text-gray-800' : 'text-gray-400'}>
                {selectedCategory ? CATEGORY_LABELS[selectedCategory] : 'Выберите категорию'}
              </span>
              <ChevronDown size={16} className="text-gray-400" />
            </button>
            {errors.category && (
              <p className="text-danger text-xs mt-1">{errors.category.message}</p>
            )}
          </div>

          {serverError && (
            <p className="text-danger text-sm text-center">{serverError}</p>
          )}

          <button
            type="submit"
            disabled={isPending}
            className="w-full py-4 bg-primary text-white rounded-2xl font-semibold text-base disabled:opacity-60 transition"
          >
            {isPending ? 'Сохранение...' : 'Опубликовать'}
          </button>

          <div className="h-4" />
        </form>
      </div>

      {/* Category bottom sheet */}
      {showCategorySheet && (
        <div className="absolute inset-0 z-50 flex flex-col justify-end">
          <div
            className="absolute inset-0 overlay-backdrop"
            onClick={() => setShowCategorySheet(false)}
          />
          <div className="relative bg-white rounded-t-3xl shadow-sheet pb-6">
            <div className="w-10 h-1 bg-gray-200 rounded-full mx-auto mt-3 mb-4" />
            <h3 className="text-base font-bold text-brand px-5 mb-3">Категория</h3>
            <div className="px-4 space-y-1">
              {CATEGORIES.map((cat) => (
                <button
                  key={cat}
                  onClick={() => {
                    setValue('category', cat);
                    setShowCategorySheet(false);
                  }}
                  className={cn(
                    'w-full flex items-center gap-3 px-4 py-3 rounded-xl text-sm text-left transition',
                    selectedCategory === cat
                      ? 'bg-primary/10 text-primary font-medium'
                      : 'text-gray-700 hover:bg-gray-50'
                  )}
                >
                  {CATEGORY_LABELS[cat]}
                </button>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
