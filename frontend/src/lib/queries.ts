import { useMutation, useQuery, useQueryClient, keepPreviousData } from '@tanstack/react-query';
import { apiClient } from '@/api/client';
import type {
  AuthResponse,
  BookingResponse,
  CreateBookingRequest,
  CreateListingRequest,
  InboxMessageResponse,
  ListingResponse,
  ListingsFilter,
  LoginRequest,
  MessageResponse,
  NotificationResponse,
  ProfileResponse,
  RegisterRequest,
  SendMessageRequest,
  SentMessageResponse,
  UpdateListingRequest,
  UpdateProfileRequest,
} from '@/types/api';

export const useRegister = () =>
  useMutation({
    mutationFn: (data: RegisterRequest) =>
      apiClient.post<MessageResponse>('/auth/register', data).then((r) => r.data),
  });

export const useLogin = () =>
  useMutation({
    mutationFn: (data: LoginRequest) =>
      apiClient.post<AuthResponse>('/auth/login', data).then((r) => r.data),
  });

export const useProfile = () =>
  useQuery<ProfileResponse>({
    queryKey: ['profile'],
    queryFn: () => apiClient.get<ProfileResponse>('/profile').then((r) => r.data),
    staleTime: 5 * 60_000,
  });

export const useUpdateProfile = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateProfileRequest) =>
      apiClient.put<ProfileResponse>('/profile', data).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['profile'] }),
  });
};

export const useListings = (filter?: ListingsFilter) =>
  useQuery<ListingResponse[]>({
    queryKey: ['listings', filter ?? {}],
    queryFn: () => {
      const params = new URLSearchParams();
      if (filter?.city) params.set('city', filter.city);
      if (filter?.category) params.set('category', filter.category);
      if (filter?.district) params.set('district', filter.district);
      if (filter?.limit != null) params.set('limit', String(filter.limit));
      if (filter?.offset != null) params.set('offset', String(filter.offset));
      const qs = params.toString();
      return apiClient.get<ListingResponse[]>(qs ? `/listings?${qs}` : '/listings').then((r) => r.data);
    },
    staleTime: 30_000,
    placeholderData: keepPreviousData,
  });

export const useListing = (id: string) =>
  useQuery<ListingResponse>({
    queryKey: ['listings', id],
    queryFn: () => apiClient.get<ListingResponse>(`/listings/${id}`).then((r) => r.data),
    enabled: !!id,
  });

export const useCreateListing = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateListingRequest) =>
      apiClient.post<ListingResponse>('/listings', data).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['listings'] }),
  });
};

export const useUpdateListing = (id: string) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateListingRequest) =>
      apiClient.put<ListingResponse>(`/listings/${id}`, data).then((r) => r.data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['listings'] });
      qc.invalidateQueries({ queryKey: ['listings', id] });
    },
  });
};

export const useDeleteListing = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiClient.delete(`/listings/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['listings'] }),
  });
};

// ── Bookings ──────────────────────────────────────────────────────────────────

export const useSellerBookings = () =>
  useQuery<BookingResponse[]>({
    queryKey: ['bookings', 'seller'],
    queryFn: () => apiClient.get<BookingResponse[]>('/bookings?role=seller').then((r) => r.data),
    refetchInterval: 15_000,
  });

export const useBuyerBookings = () =>
  useQuery<BookingResponse[]>({
    queryKey: ['bookings', 'buyer'],
    queryFn: () => apiClient.get<BookingResponse[]>('/bookings').then((r) => r.data),
  });

export const useBuyerBookingForListing = (listingId: string) =>
  useQuery<BookingResponse | null>({
    queryKey: ['bookings', 'listing', listingId],
    queryFn: () =>
      apiClient.get<BookingResponse | null>(`/bookings/listing/${listingId}`).then((r) => r.data),
    enabled: !!listingId,
  });

export const useCreateBooking = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateBookingRequest) =>
      apiClient.post<BookingResponse>('/bookings', data).then((r) => r.data),
    onSuccess: (_, vars) => {
      qc.invalidateQueries({ queryKey: ['bookings', 'listing', vars.listing_id] });
      qc.invalidateQueries({ queryKey: ['bookings', 'buyer'] });
    },
  });
};

export const useUpdateBookingStatus = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, status }: { id: string; status: string }) =>
      apiClient.patch<BookingResponse>(`/bookings/${id}`, { status }).then((r) => r.data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['bookings'] });
      qc.invalidateQueries({ queryKey: ['notifications'] });
    },
  });
};

// ── Messages ──────────────────────────────────────────────────────────────────

export const useInboxMessages = () =>
  useQuery<InboxMessageResponse[]>({
    queryKey: ['messages', 'inbox'],
    queryFn: () => apiClient.get<InboxMessageResponse[]>('/messages/inbox').then((r) => r.data),
  });

export const useSentMessages = () =>
  useQuery<SentMessageResponse[]>({
    queryKey: ['messages', 'sent'],
    queryFn: () => apiClient.get<SentMessageResponse[]>('/messages/sent').then((r) => r.data),
  });

export const useSendMessage = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: SendMessageRequest) =>
      apiClient.post('/messages', data).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['messages'] }),
  });
};

// ── Notifications ─────────────────────────────────────────────────────────────

export const useNotifications = () =>
  useQuery<NotificationResponse[]>({
    queryKey: ['notifications'],
    queryFn: () => apiClient.get<NotificationResponse[]>('/notifications').then((r) => r.data),
  });

export const useUnreadCount = () =>
  useQuery<{ count: number }>({
    queryKey: ['notifications', 'unread'],
    queryFn: () => apiClient.get<{ count: number }>('/notifications/unread-count').then((r) => r.data),
    refetchInterval: 30_000,
  });

export const useMarkNotificationsRead = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => apiClient.put('/notifications/read', {}).then((r) => r.data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notifications'] }),
  });
};
