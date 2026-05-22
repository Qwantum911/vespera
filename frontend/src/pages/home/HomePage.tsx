import { useState, useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { SlidersHorizontal, RefreshCw, WifiOff, X, Check } from 'lucide-react';
import { useListings } from '@/lib/queries';
import ListingCard from '@/components/ListingCard';
import AdBanner from '@/components/AdBanner';
import SkeletonCard from '@/components/SkeletonCard';
import EmptyState from '@/components/EmptyState';
import CategoryChips from '@/components/CategoryChips';
import { CATEGORY_LABELS, UZBEKISTAN_CITIES, type Category, type ListingResponse } from '@/types/api';
import { cn } from '@/lib/utils';

const AD_EVERY = 5;

type FeedItem =
  | { type: 'listing'; data: ListingResponse; key: string }
  | { type: 'ad'; adIndex: number; key: string };

export default function HomePage() {
  const navigate = useNavigate();
  const [selectedCat, setSelectedCat] = useState<Category | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [showFilterSheet, setShowFilterSheet] = useState(false);
  const [selectedCity, setSelectedCity] = useState<string>('');
  const [pendingCity, setPendingCity] = useState<string>('');

  const { data: listings, isLoading, isError, refetch, isFetching } = useListings(
    selectedCity ? { city: selectedCity } : undefined
  );

  const filtered = useMemo(() => {
    let result = listings ?? [];

    if (selectedCat) {
      result = result.filter((l) => l.category === selectedCat);
    }

    const q = searchQuery.trim().toLowerCase();
    if (q) {
      result = result.filter((l) =>
        l.title.toLowerCase().includes(q) ||
        l.description.toLowerCase().includes(q) ||
        l.city.toLowerCase().includes(q) ||
        l.district.toLowerCase().includes(q) ||
        (CATEGORY_LABELS[l.category as Category] ?? l.category).toLowerCase().includes(q)
      );
    }

    return result;
  }, [listings, selectedCat, searchQuery]);

  const feed = useMemo<FeedItem[]>(() => {
    const items: FeedItem[] = [];
    let adIdx = 0;
    filtered.forEach((listing, i) => {
      items.push({ type: 'listing', data: listing, key: listing.id });
      if ((i + 1) % AD_EVERY === 0) {
        items.push({ type: 'ad', adIndex: adIdx++, key: `ad-${adIdx}` });
      }
    });
    return items;
  }, [filtered]);

  const hasActiveFilter = !!selectedCity;

  return (
    <div className="flex-1 flex flex-col overflow-hidden bg-surface">
      {/* Search + filter */}
      <div className="bg-white px-4 pt-2 pb-3 shrink-0">
        <div className="flex items-center gap-2">
          <div className="flex-1 flex items-center gap-2 bg-surface rounded-2xl px-3 py-2.5">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="text-gray-400 shrink-0">
              <circle cx="11" cy="11" r="8" />
              <path d="m21 21-4.35-4.35" />
            </svg>
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Поиск объявлений..."
              className="flex-1 bg-transparent text-sm text-gray-700 placeholder-gray-400 outline-none min-w-0"
            />
            {searchQuery && (
              <button onClick={() => setSearchQuery('')} className="shrink-0 text-gray-400">
                <X size={14} />
              </button>
            )}
          </div>
          <button
            onClick={() => { setPendingCity(selectedCity); setShowFilterSheet(true); }}
            className={cn(
              'w-10 h-10 rounded-2xl flex items-center justify-center shrink-0 transition',
              hasActiveFilter ? 'bg-primary text-white' : 'bg-surface text-gray-600'
            )}
          >
            <SlidersHorizontal size={18} />
          </button>
        </div>
        {(selectedCity || searchQuery) && (
          <div className="flex gap-2 mt-2 flex-wrap">
            {selectedCity && (
              <span className="flex items-center gap-1 px-2.5 py-1 bg-primary/10 text-primary rounded-full text-xs font-medium">
                {selectedCity}
                <button onClick={() => setSelectedCity('')}><X size={10} /></button>
              </span>
            )}
            {searchQuery && (
              <span className="flex items-center gap-1 px-2.5 py-1 bg-gray-100 text-gray-600 rounded-full text-xs">
                «{searchQuery}»
                <button onClick={() => setSearchQuery('')}><X size={10} /></button>
              </span>
            )}
          </div>
        )}
      </div>

      {/* Category chips */}
      <div className="bg-white border-b border-gray-100 shrink-0">
        <CategoryChips selected={selectedCat} onSelect={setSelectedCat} />
      </div>

      {/* Feed */}
      <div className="flex-1 overflow-y-auto scrollbar-hide">
        {isError ? (
          <div className="flex flex-col items-center justify-center py-16 px-6 text-center gap-4">
            <WifiOff size={40} className="text-gray-300" />
            <p className="text-sm text-gray-500">Нет соединения с сервером</p>
            <button
              onClick={() => refetch()}
              className="flex items-center gap-2 px-4 py-2 bg-primary text-white rounded-xl text-sm font-medium"
            >
              <RefreshCw size={14} />
              Повторить
            </button>
          </div>
        ) : isLoading ? (
          <div className="flex flex-col gap-3 p-4">
            {Array.from({ length: 4 }).map((_, i) => <SkeletonCard key={i} />)}
          </div>
        ) : filtered.length === 0 ? (
          <EmptyState />
        ) : (
          <div className="flex flex-col gap-3 p-4 pb-4">
            {isFetching && !isLoading && (
              <div className="flex items-center justify-center gap-2 py-2 text-xs text-gray-400">
                <RefreshCw size={12} className="animate-spin" />
                Обновление...
              </div>
            )}
            {feed.map((item) =>
              item.type === 'listing' ? (
                <ListingCard
                  key={item.key}
                  listing={item.data}
                  onClick={() => navigate(`/listings/${item.data.id}`)}
                />
              ) : (
                <AdBanner key={item.key} index={item.adIndex} />
              )
            )}
          </div>
        )}
      </div>

      {/* Filter bottom sheet */}
      {showFilterSheet && (
        <div className="absolute inset-0 z-50 flex flex-col justify-end">
          <div className="absolute inset-0 overlay-backdrop" onClick={() => setShowFilterSheet(false)} />
          <div className="relative bg-white rounded-t-3xl shadow-sheet pb-6">
            <div className="w-10 h-1 bg-gray-200 rounded-full mx-auto mt-3 mb-4" />
            <div className="flex items-center justify-between px-5 mb-4">
              <h3 className="text-base font-bold text-brand">Фильтры</h3>
              {pendingCity && (
                <button onClick={() => setPendingCity('')} className="text-xs text-gray-400 flex items-center gap-1">
                  <X size={12} /> Сбросить
                </button>
              )}
            </div>

            <div className="px-5 mb-5">
              <p className="text-xs font-semibold text-gray-500 mb-2">Город</p>
              <div className="grid grid-cols-2 gap-2">
                {UZBEKISTAN_CITIES.map((city) => (
                  <button
                    key={city}
                    onClick={() => setPendingCity(city === pendingCity ? '' : city)}
                    className={cn(
                      'flex items-center justify-between px-3 py-2.5 rounded-xl border text-sm transition',
                      pendingCity === city
                        ? 'border-primary bg-primary/5 text-primary font-medium'
                        : 'border-gray-200 text-gray-700'
                    )}
                  >
                    {city}
                    {pendingCity === city && <Check size={14} />}
                  </button>
                ))}
              </div>
            </div>

            <div className="px-5">
              <button
                onClick={() => { setSelectedCity(pendingCity); setShowFilterSheet(false); }}
                className="w-full py-4 bg-primary text-white rounded-2xl font-semibold text-base"
              >
                Применить{pendingCity ? ` · ${pendingCity}` : ''}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
