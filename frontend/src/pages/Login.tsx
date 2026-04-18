// =============================================================================
// ShaabUni — Login Page
// Clean, centered login card with university branding.
// =============================================================================

import { useState, type FormEvent } from "react";
import { Navigate } from "react-router-dom";
import { User, Lock, Eye, EyeOff, GraduationCap, AlertCircle } from "lucide-react";
import { useAuth, getErrorMessage } from "@/contexts/AuthContext";
import { Button, Input } from "@/components";

export default function LoginPage() {
  const { login, isAuthenticated, isLoading: authLoading } = useAuth();

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);

  // If already authenticated, redirect to dashboard.
  if (authLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-gray-50">
        <div className="spinner spinner-dark w-10 h-10" />
      </div>
    );
  }

  if (isAuthenticated) {
    return <Navigate to="/" replace />;
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");

    if (!username.trim()) {
      setError("يرجى إدخال اسم المستخدم");
      return;
    }
    if (!password) {
      setError("يرجى إدخال كلمة المرور");
      return;
    }

    setIsSubmitting(true);
    try {
      await login(username.trim(), password);
    } catch (err: unknown) {
      setError(getErrorMessage(err));
    } finally {
      setIsSubmitting(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-navy-950 via-navy-900 to-navy-800 px-4 py-8">
      {/* Decorative background shapes */}
      <div className="absolute inset-0 overflow-hidden pointer-events-none">
        <div className="absolute -top-24 -right-24 w-96 h-96 bg-gold-400/10 rounded-full blur-3xl" />
        <div className="absolute -bottom-32 -left-32 w-[500px] h-[500px] bg-navy-600/20 rounded-full blur-3xl" />
        <div className="absolute top-1/3 left-1/4 w-64 h-64 bg-gold-300/5 rounded-full blur-2xl" />
      </div>

      {/* Login Card */}
      <div className="relative w-full max-w-md animate-fade-in">
        {/* Card */}
        <div className="bg-white rounded-2xl shadow-2xl shadow-black/20 overflow-hidden">
          {/* Header with university branding */}
          <div className="bg-gradient-to-l from-navy-900 to-navy-800 px-8 py-8 text-center">
            {/* Logo */}
            <div className="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-gold-400 mb-4 shadow-lg">
              <GraduationCap size={32} className="text-navy-950" />
            </div>

            <h1 className="text-2xl font-bold text-white mb-1">
              جامعة شعب
            </h1>
            <p className="text-navy-200 text-sm">
              نظام إدارة الجامعة — تسجيل الدخول
            </p>
          </div>

          {/* Form */}
          <form onSubmit={handleSubmit} className="px-8 py-8 space-y-5">
            {/* Error Alert */}
            {error && (
              <div
                className="flex items-center gap-2 p-3 bg-red-50 border border-red-200 rounded-lg text-sm text-red-700 animate-fade-in"
                role="alert"
              >
                <AlertCircle size={18} className="shrink-0 text-red-500" />
                <span>{error}</span>
              </div>
            )}

            {/* Username */}
            <Input
              id="login-username"
              label="اسم المستخدم"
              type="text"
              placeholder="أدخل اسم المستخدم"
              autoComplete="username"
              autoFocus
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              icon={<User size={18} />}
              disabled={isSubmitting}
            />

            {/* Password */}
            <div className="relative">
              <Input
                id="login-password"
                label="كلمة المرور"
                type={showPassword ? "text" : "password"}
                placeholder="أدخل كلمة المرور"
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                icon={<Lock size={18} />}
                disabled={isSubmitting}
              />
              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                className="absolute left-3 top-[38px] text-gray-400 hover:text-gray-600 transition-colors"
                tabIndex={-1}
                aria-label={showPassword ? "إخفاء كلمة المرور" : "إظهار كلمة المرور"}
              >
                {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
              </button>
            </div>

            {/* Submit Button */}
            <Button
              type="submit"
              fullWidth
              size="lg"
              isLoading={isSubmitting}
              className="mt-2"
            >
              تسجيل الدخول
            </Button>
          </form>

          {/* Footer */}
          <div className="px-8 pb-6 text-center">
            <p className="text-xs text-gray-400">
              © {new Date().getFullYear()} جامعة شعب — جميع الحقوق محفوظة
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
