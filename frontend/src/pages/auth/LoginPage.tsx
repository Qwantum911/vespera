import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Eye, EyeOff, Mail } from 'lucide-react';
import { loginSchema, type LoginForm } from '@/lib/schemas';
import { useLogin } from '@/lib/queries';
import { useAuthStore } from '@/store/auth';
import { getApiError } from '@/api/client';

export default function LoginPage() {
  const navigate = useNavigate();
  const { setAuth } = useAuthStore();
  const [showPwd, setShowPwd] = useState(false);
  const [serverError, setServerError] = useState('');
  const loginMutation = useLogin();

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<LoginForm>({
    resolver: zodResolver(loginSchema),
    defaultValues: { phone: '+998', password: '' },
  });

  const onSubmit = async (data: LoginForm) => {
    setServerError('');
    try {
      const res = await loginMutation.mutateAsync(data);
      setAuth(res.access_token);
      navigate('/', { replace: true });
    } catch (err) {
      setServerError(getApiError(err));
    }
  };

  return (
    <div className="flex-1 overflow-y-auto bg-surface flex flex-col">
      <div className="flex-1 flex flex-col items-center justify-center px-6 py-10">
        <h1 className="font-serif text-5xl text-brand mb-10">Vespera</h1>

        <div className="w-full">
          <h2 className="text-2xl font-bold text-brand mb-6 text-center">Авторизация</h2>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
            <div>
              <input
                {...register('phone')}
                type="tel"
                placeholder="Email или номер телефона"
                className="w-full px-4 py-3.5 bg-white rounded-2xl text-sm text-gray-800 placeholder-gray-400 border border-transparent focus:border-gray-300 focus:outline-none transition"
              />
              {errors.phone && (
                <p className="text-danger text-xs mt-1 px-1">{errors.phone.message}</p>
              )}
            </div>

            <div className="relative">
              <input
                {...register('password')}
                type={showPwd ? 'text' : 'password'}
                placeholder="Пароль"
                className="w-full px-4 py-3.5 bg-white rounded-2xl text-sm text-gray-800 placeholder-gray-400 border border-transparent focus:border-gray-300 focus:outline-none transition pr-12"
              />
              <button
                type="button"
                onClick={() => setShowPwd((v) => !v)}
                className="absolute right-4 top-1/2 -translate-y-1/2 text-gray-400"
              >
                {showPwd ? <Eye size={18} /> : <EyeOff size={18} />}
              </button>
              {errors.password && (
                <p className="text-danger text-xs mt-1 px-1">{errors.password.message}</p>
              )}
            </div>

            {serverError && (
              <p className="text-danger text-sm text-center px-1">{serverError}</p>
            )}

            <button
              type="submit"
              disabled={isSubmitting || loginMutation.isPending}
              className="w-full py-4 bg-primary text-white rounded-2xl font-semibold text-base transition hover:bg-primary-hover disabled:opacity-60 mt-2"
            >
              {loginMutation.isPending ? 'Вход...' : 'Войти'}
            </button>
          </form>

          <div className="flex items-center gap-3 my-5">
            <div className="flex-1 h-px bg-gray-200" />
            <span className="text-xs text-gray-400">или войти через</span>
            <div className="flex-1 h-px bg-gray-200" />
          </div>

          <div className="grid grid-cols-3 gap-2">
            {[
              { icon: '🇬', label: 'Google' },
              { icon: '🍎', label: 'Apple' },
              { icon: null, label: 'Почта', IconComp: Mail },
            ].map(({ label, IconComp }) => (
              <button
                key={label}
                className="flex items-center justify-center gap-2 py-3 bg-white rounded-2xl text-sm font-medium text-gray-700 border border-gray-100 transition hover:bg-gray-50"
              >
                {IconComp ? <IconComp size={16} className="text-gray-500" /> : null}
                <span>{label}</span>
              </button>
            ))}
          </div>

          <div className="mt-6 text-center space-y-3">
            <button className="text-primary text-sm font-medium">Забыли пароль?</button>
            <p className="text-sm text-gray-500">
              Нет аккаунта?{' '}
              <Link to="/register" className="text-primary font-semibold">
                Зарегистрироваться
              </Link>
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
