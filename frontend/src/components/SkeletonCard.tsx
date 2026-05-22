export default function SkeletonCard() {
  return (
    <div className="bg-white rounded-2xl overflow-hidden shadow-card flex items-stretch animate-pulse">
      <div className="w-28 shrink-0 bg-gray-200" style={{ minHeight: 96 }} />
      <div className="flex-1 px-3 py-3 flex flex-col justify-between">
        <div>
          <div className="h-3.5 bg-gray-200 rounded w-3/4 mb-2" />
          <div className="h-3 bg-gray-100 rounded w-1/2" />
        </div>
        <div>
          <div className="h-3 bg-gray-100 rounded w-2/5 mb-1" />
          <div className="h-3 bg-gray-100 rounded w-1/4" />
        </div>
      </div>
    </div>
  );
}
