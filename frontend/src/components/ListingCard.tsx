import { MapPin } from 'lucide-react';
import type { ListingResponse } from '@/types/api';
import { timeAgo, getCategoryPlaceholder } from '@/lib/utils';

interface ListingCardProps {
  listing: ListingResponse;
  onClick: () => void;
}

export default function ListingCard({ listing, onClick }: ListingCardProps) {
  const photo = listing.photos?.[0] ?? getCategoryPlaceholder(listing.category);

  return (
    <button
      onClick={onClick}
      className="w-full bg-white rounded-2xl overflow-hidden shadow-card flex items-stretch text-left transition-transform active:scale-[0.98]"
    >
      <div className="w-28 shrink-0 relative overflow-hidden">
        <img
          src={photo}
          alt={listing.title}
          className="w-full h-full object-cover"
          style={{ minHeight: 96 }}
          onError={(e) => {
            const img = e.target as HTMLImageElement;
            const fallback = getCategoryPlaceholder(listing.category);
            if (img.src !== fallback) img.src = fallback;
          }}
        />
      </div>
      <div className="flex-1 px-3 py-3 flex flex-col justify-between min-w-0">
        <div>
          <h3 className="font-semibold text-brand text-sm leading-snug line-clamp-2">
            {listing.title}
          </h3>
        </div>
        <div className="mt-1">
          <div className="flex items-center gap-1 text-gray-500 text-xs">
            <MapPin size={11} strokeWidth={2} />
            <span className="truncate">
              {listing.city}, {listing.district}
            </span>
          </div>
          <p className="text-gray-400 text-[11px] mt-0.5">{timeAgo(listing.created_at)}</p>
        </div>
      </div>
    </button>
  );
}
