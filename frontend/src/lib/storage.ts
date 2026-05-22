export interface Booking {
  id: string;
  listingId: string;
  listingTitle: string;
  listingPhoto: string;
  sellerId: string;
  buyerId: string;
  buyerPhone: string;
  message: string;
  createdAt: string;
  status: 'pending' | 'approved' | 'declined';
}

export interface ChatMsg {
  id: string;
  listingId: string;
  listingTitle: string;
  sellerId: string;
  buyerId: string;
  message: string;
  sentAt: string;
}

export interface AppNotification {
  id: string;
  type: 'booking_approved' | 'booking_declined' | 'booking_request';
  title: string;
  body: string;
  listingId: string;
  createdAt: string;
  read: boolean;
}

function read<T>(key: string): T[] {
  try { return JSON.parse(localStorage.getItem(key) ?? '[]'); } catch { return []; }
}
function write<T>(key: string, data: T[]) {
  localStorage.setItem(key, JSON.stringify(data));
  // Dispatch to same-tab listeners (native 'storage' event only fires in OTHER tabs)
  window.dispatchEvent(new StorageEvent('storage', { key, storageArea: localStorage }));
}

// ─── Bookings ────────────────────────────────────────────────────────────────

const BOOKINGS_KEY = 'vespera-bookings';

export function getBookings(): Booking[] { return read<Booking>(BOOKINGS_KEY); }

export function addBooking(b: Omit<Booking, 'id' | 'createdAt' | 'status'>): Booking {
  const booking: Booking = { ...b, id: crypto.randomUUID(), createdAt: new Date().toISOString(), status: 'pending' };
  write(BOOKINGS_KEY, [...getBookings(), booking]);
  return booking;
}

export function updateBookingStatus(id: string, status: Booking['status']) {
  write(BOOKINGS_KEY, getBookings().map((b) => (b.id === id ? { ...b, status } : b)));
}

export function getBookingsForListing(listingId: string): Booking[] {
  return getBookings().filter((b) => b.listingId === listingId);
}

export function getUserBooking(buyerId: string, listingId: string): Booking | undefined {
  return getBookings().find((b) => b.buyerId === buyerId && b.listingId === listingId);
}

// ─── Seller inbox (messages from buyers, per seller) ─────────────────────────

export interface InboxMsg {
  id: string;
  listingId: string;
  listingTitle: string;
  sellerId: string;
  buyerId: string;
  buyerPhone: string;
  message: string;
  sentAt: string;
}

const inboxKey = (userId: string) => `vespera-inbox-${userId}`;

export function getInboxMessages(userId: string): InboxMsg[] { return read<InboxMsg>(inboxKey(userId)); }

export function addInboxMessage(m: Omit<InboxMsg, 'id' | 'sentAt'>): InboxMsg {
  const msg: InboxMsg = { ...m, id: crypto.randomUUID(), sentAt: new Date().toISOString() };
  write(inboxKey(m.sellerId), [msg, ...getInboxMessages(m.sellerId)]);
  return msg;
}

// ─── Chat messages (per buyer) ────────────────────────────────────────────────

const chatKey = (userId: string) => `vespera-chat-${userId}`;

export function getChatMessages(userId: string): ChatMsg[] { return read<ChatMsg>(chatKey(userId)); }

export function addChatMessage(m: Omit<ChatMsg, 'id' | 'sentAt'>): ChatMsg {
  const msg: ChatMsg = { ...m, id: crypto.randomUUID(), sentAt: new Date().toISOString() };
  write(chatKey(m.buyerId), [...getChatMessages(m.buyerId), msg]);
  return msg;
}

// ─── Notifications (per recipient) ───────────────────────────────────────────

const notifKey = (userId: string) => `vespera-notifications-${userId}`;

export function getNotifications(userId: string): AppNotification[] { return read<AppNotification>(notifKey(userId)); }

export function addNotification(n: Omit<AppNotification, 'id' | 'createdAt' | 'read'>, targetUserId: string): AppNotification {
  const notif: AppNotification = { ...n, id: crypto.randomUUID(), createdAt: new Date().toISOString(), read: false };
  write(notifKey(targetUserId), [notif, ...getNotifications(targetUserId)]);
  return notif;
}

export function markNotificationsRead(userId: string) {
  write(notifKey(userId), getNotifications(userId).map((n) => ({ ...n, read: true })));
}

export function getUnreadCount(userId: string): number {
  return getNotifications(userId).filter((n) => !n.read).length;
}
