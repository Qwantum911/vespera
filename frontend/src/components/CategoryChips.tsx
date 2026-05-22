import { CATEGORIES, CATEGORY_LABELS, CATEGORY_ICONS, type Category } from '@/types/api';
import { cn } from '@/lib/utils';

interface CategoryChipsProps {
  selected: Category | null;
  onSelect: (cat: Category | null) => void;
}

export default function CategoryChips({ selected, onSelect }: CategoryChipsProps) {
  return (
    <div className="flex gap-2 overflow-x-auto scrollbar-hide px-4 py-2">
      <button
        onClick={() => onSelect(null)}
        className={cn(
          'shrink-0 px-3 py-1.5 rounded-full text-xs font-medium transition-colors',
          selected === null
            ? 'bg-brand text-white'
            : 'bg-white text-gray-600 border border-gray-200'
        )}
      >
        Все
      </button>
      {CATEGORIES.map((cat) => (
        <button
          key={cat}
          onClick={() => onSelect(selected === cat ? null : cat)}
          className={cn(
            'shrink-0 flex items-center gap-1 px-3 py-1.5 rounded-full text-xs font-medium transition-colors',
            selected === cat
              ? 'bg-brand text-white'
              : 'bg-white text-gray-600 border border-gray-200'
          )}
        >
          <span>{CATEGORY_ICONS[cat]}</span>
          <span>{CATEGORY_LABELS[cat]}</span>
        </button>
      ))}
    </div>
  );
}
