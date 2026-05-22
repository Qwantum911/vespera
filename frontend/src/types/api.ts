export type Role = 'client' | 'master';

export type Category =
  | 'мебель'
  | 'техника'
  | 'одежда'
  | 'детское'
  | 'стройматериалы'
  | 'другое';

export const CATEGORIES: Category[] = [
  'мебель',
  'техника',
  'одежда',
  'детское',
  'стройматериалы',
  'другое',
];

export const CATEGORY_LABELS: Record<Category, string> = {
  мебель: 'Мебель',
  техника: 'Техника',
  одежда: 'Одежда',
  детское: 'Детское',
  стройматериалы: 'Стройматериалы',
  другое: 'Другое',
};

export const CATEGORY_ICONS: Record<Category, string> = {
  мебель: '🛋️',
  техника: '📱',
  одежда: '👕',
  детское: '🧸',
  стройматериалы: '🔨',
  другое: '📦',
};

export const UZBEKISTAN_CITIES = [
  'Ташкент',
  'Самарканд',
  'Бухара',
  'Наманган',
  'Андижан',
  'Нукус',
  'Фергана',
  'Карши',
  'Термез',
  'Коканд',
];

export const TASHKENT_DISTRICTS = [
  'Юнусабад',
  'Чиланзар',
  'Мирзо-Улугбекский',
  'Яккасарай',
  'Учтепа',
  'Бектемир',
  'Сергели',
  'Шайхантахур',
  'Алмазар',
  'Яшнабад',
  'Мирабад',
];

// Auth
export interface RegisterRequest {
  phone: string;
  password: string;
  role: Role;
}

export interface LoginRequest {
  phone: string;
  password: string;
}

export interface AuthResponse {
  access_token: string;
  token_type: 'Bearer';
}

export interface MessageResponse {
  message: string;
}

// Listings
export interface ListingResponse {
  id: string;
  user_id: string;
  title: string;
  description: string;
  category: Category;
  city: string;
  district: string;
  photos: string[];
  is_active: boolean;
  created_at: string;
}

export interface CreateListingRequest {
  title: string;
  description: string;
  category: Category;
  city: string;
  district: string;
  photos: string[];
}

export interface UpdateListingRequest {
  title?: string;
  description?: string;
  category?: string;
  city?: string;
  district?: string;
  photos?: string[];
}

export interface ProfileResponse {
  id: string;
  phone: string;
  role: Role;
  name: string;
  avatar: string;
  created_at: string;
  updated_at: string;
}

export interface UpdateProfileRequest {
  name: string;
  avatar: string;
}

export interface ListingsFilter {
  city?: string;
  category?: string;
  district?: string;
  limit?: number;
  offset?: number;
}

// Bookings
export interface BookingResponse {
  id: string;
  listing_id: string;
  listing_title: string;
  buyer_id: string;
  buyer_phone: string;
  seller_id: string;
  message: string;
  status: 'pending' | 'approved' | 'declined';
  created_at: string;
  updated_at: string;
}

export interface CreateBookingRequest {
  listing_id: string;
  message: string;
}

// Messages
export interface InboxMessageResponse {
  id: string;
  listing_id: string;
  listing_title: string;
  buyer_id: string;
  buyer_phone: string;
  seller_id: string;
  message: string;
  sent_at: string;
}

export interface SentMessageResponse {
  id: string;
  listing_id: string;
  listing_title: string;
  seller_id: string;
  message: string;
  sent_at: string;
}

export interface SendMessageRequest {
  listing_id: string;
  message: string;
}

// Notifications
export interface NotificationResponse {
  id: string;
  type: 'booking_request' | 'booking_approved' | 'booking_declined';
  title: string;
  body: string;
  listing_id: string | null;
  read: boolean;
  created_at: string;
}

export interface ApiError {
  error: string;
}

export interface JWTPayload {
  sub: string;
  phone: string;
  role: Role;
  exp: number;
  iat: number;
}
