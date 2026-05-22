import { z } from 'zod';

export const registerSchema = z.object({
  phone: z
    .string()
    .regex(/^\+998\d{9}$/, 'Формат: +998XXXXXXXXX'),
  password: z.string().min(6, 'Минимум 6 символов'),
  role: z.enum(['client', 'master'] as const),
});

export const loginSchema = z.object({
  phone: z.string().min(1, 'Введите номер телефона'),
  password: z.string().min(1, 'Введите пароль'),
});

export const listingSchema = z.object({
  title: z.string().min(3, 'Минимум 3 символа').max(150, 'Максимум 150 символов'),
  description: z.string().min(10, 'Минимум 10 символов'),
  category: z.enum(
    ['мебель', 'техника', 'одежда', 'детское', 'стройматериалы', 'другое'] as const,
    { errorMap: () => ({ message: 'Выберите категорию' }) }
  ),
  city: z.string().min(2, 'Введите город'),
  district: z.string().min(2, 'Введите район'),
  photos: z.array(z.string()).default([]),
});

export type RegisterForm = z.infer<typeof registerSchema>;
export type LoginForm = z.infer<typeof loginSchema>;
export type ListingForm = z.infer<typeof listingSchema>;
