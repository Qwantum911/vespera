interface AdBannerProps {
  index: number;
}

const ADS = [
  {
    brand: 'ZARA',
    image: 'https://images.unsplash.com/photo-1490481651871-ab68de25d43d?w=400&q=80',
    headline: 'Новая коллекция весна-лето',
    body: 'Скидки до 30% на новую весенную коллекцию. Минимализм и стиль для вашего гардероба.',
  },
  {
    brand: 'IKEA',
    image: 'https://images.unsplash.com/photo-1555041469-a586c61ea9bc?w=400&q=80',
    headline: 'Мебель для вашего дома',
    body: 'Качественная мебель по доступным ценам. Доставка по всему Узбекистану.',
  },
  {
    brand: 'Samsung',
    image: 'https://images.unsplash.com/photo-1610945415295-d9bbf067e59c?w=400&q=80',
    headline: 'Galaxy S25 Ultra',
    body: 'Новейший флагман с AI-камерой. Предзаказ со скидкой 15%.',
  },
];

export default function AdBanner({ index }: AdBannerProps) {
  const ad = ADS[index % ADS.length];

  return (
    <div className="bg-white rounded-2xl overflow-hidden shadow-card flex items-stretch">
      <div className="w-28 shrink-0 overflow-hidden">
        <img
          src={ad.image}
          alt={ad.brand}
          className="w-full h-full object-cover"
          style={{ minHeight: 110 }}
        />
      </div>
      <div className="flex-1 px-3 py-3 flex flex-col justify-between min-w-0">
        <div className="flex items-start justify-between gap-2">
          <span className="text-sm font-bold text-brand">{ad.brand}</span>
          <span className="text-[10px] text-gray-400 bg-gray-100 px-1.5 py-0.5 rounded shrink-0">
            Реклама
          </span>
        </div>
        <p className="text-xs font-semibold text-gray-800 leading-snug mt-1">{ad.headline}</p>
        <p className="text-[11px] text-gray-500 mt-1 line-clamp-2">{ad.body}</p>
      </div>
    </div>
  );
}
