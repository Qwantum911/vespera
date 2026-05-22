import { useState } from 'react';
import { useNavigate, Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Eye, EyeOff } from 'lucide-react';
import { registerSchema, type RegisterForm } from '@/lib/schemas';
import { useRegister } from '@/lib/queries';
import { getApiError } from '@/api/client';
import { useToast } from '@/components/Toast';

export default function RegisterPage() {
  const navigate = useNavigate();
  const { showToast } = useToast();
  const [showPwd, setShowPwd] = useState(false);
  const [serverError, setServerError] = useState('');
  const registerMutation = useRegister();

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<RegisterForm>({
    resolver: zodResolver(registerSchema),
    defaultValues: { phone: '+998', password: '', role: 'client' },
  });

  const role = watch('role');

  const onSubmit = async (data: RegisterForm) => {
    setServerError('');
    try {
      await registerMutation.mutateAsync(data);
      showToast('Аккаунт создан! Войдите в систему.', 'success');
      navigate('/login', { replace: true });
    } catch (err) {
      const msg = getApiError(err);
      if (msg.includes('phone') || msg.includes('already')) {
        setServerError('Этот номер уже зарегистрирован');
      } else {
        setServerError(msg);
      }
    }
  };

  return (
    <div className="flex-1 overflow-y-auto bg-surface flex flex-col">
      <div className="flex-1 flex flex-col items-center justify-center px-6 py-10">
        <h1 className="font-serif text-5xl text-brand mb-10">Vespera</h1>

        <div className="w-full">
          <h2 className="text-2xl font-bold text-brand mb-6 text-center">Регистрация</h2>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
            <div>
              <input
                {...register('phone')}
                type="tel"
                placeholder="+998XXXXXXXXX"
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
                placeholder="Пароль (минимум 6 символов)"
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

            <div>
              <p className="text-xs text-gray-500 mb-2 px-1">Вы хотите:</p>
              <div className="grid grid-cols-2 gap-2">
                {([
                  { value: 'master', label: 'Отдавать вещи', emoji: '🎁' },
                  { value: 'client', label: 'Получать вещи', emoji: '📦' },
                ] as const).map(({ value, label, emoji }) => (
                  <button
                    key={value}
                    type="button"
                    onClick={() => setValue('role', value)}
                    className={`py-3 rounded-2xl text-sm font-medium border-2 transition ${
                      role === value
                        ? 'border-primary bg-primary/5 text-primary'
                        : 'border-gray-200 bg-white text-gray-600'
                    }`}
                  >
                    <span className="block text-lg mb-0.5">{emoji}</span>
                    {label}
                  </button>
                ))}
              </div>
            </div>

            {serverError && (
              <p className="text-danger text-sm text-center px-1">{serverError}</p>
            )}

            <button
              type="submit"
              disabled={isSubmitting || registerMutation.isPending}
              className="w-full py-4 bg-primary text-white rounded-2xl font-semibold text-base transition hover:bg-primary-hover disabled:opacity-60 mt-2"
            >
              {registerMutation.isPending ? 'Создание...' : 'Создать аккаунт'}
            </button>
          </form>

          <div className="mt-6 text-center">
            <p className="text-sm text-gray-500">
              Уже есть аккаунт?{' '}
              <Link to="/login" className="text-primary font-semibold">
                Войти
              </Link>
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
