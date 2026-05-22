export function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diff / 60_000);
  if (mins < 1) return 'только что';
  if (mins < 60) return `${mins} мин. назад`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours} ч. назад`;
  const days = Math.floor(hours / 24);
  if (days < 7) return `${days} дн. назад`;
  return new Date(iso).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' });
}

export function formatPhone(phone: string): string {
  const digits = phone.replace(/\D/g, '');
  if (digits.length === 12 && digits.startsWith('998')) {
    return `+${digits.slice(0, 3)} ${digits.slice(3, 5)} ${digits.slice(5, 8)} ${digits.slice(8, 10)} ${digits.slice(10)}`;
  }
  return phone;
}

export function cn(...classes: (string | undefined | null | false)[]): string {
  return classes.filter(Boolean).join(' ');
}

const makeSvgPlaceholder = (bg: string, icon: string) =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="${bg}"/><text x="200" y="162" font-family="sans-serif" font-size="52" text-anchor="middle">${icon}</text></svg>`
  )}`;

const CATEGORY_PLACEHOLDERS: Record<string, string> = {
  мебель:         makeSvgPlaceholder('#f0ede8', '🪑'),
  техника:        makeSvgPlaceholder('#e8ecf4', '📱'),
  одежда:         makeSvgPlaceholder('#f4e8f0', '👗'),
  детское:        makeSvgPlaceholder('#f0f4e8', '🧸'),
  стройматериалы: makeSvgPlaceholder('#ede8e8', '🔧'),
  другое:         makeSvgPlaceholder('#ebebeb', '📦'),
};

const DEFAULT_PLACEHOLDER = makeSvgPlaceholder('#ebebeb', '📦');

export function getCategoryPlaceholder(category: string): string {
  return CATEGORY_PLACEHOLDERS[category] ?? DEFAULT_PLACEHOLDER;
}
