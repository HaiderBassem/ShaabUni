import type { ReactNode } from "react";
import { Navigate } from "react-router-dom";
import { useAuth } from "@/contexts/AuthContext";

interface RequireRoleProps {
  /** User must have at least one of these roles (e.g. super_admin, accountant). */
  allow: string[];
  children: ReactNode;
}

/**
 * Guards children behind role checks. Users without a matching role are redirected home.
 */
export function RequireRole({ allow, children }: RequireRoleProps) {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="min-h-[40vh] flex flex-col items-center justify-center gap-3">
        <div className="spinner spinner-dark w-10 h-10" />
        <p className="text-sm text-gray-500">جاري التحقق من الصلاحيات...</p>
      </div>
    );
  }

  const roles = user?.roles ?? [];
  const permitted = roles.some((r) => allow.includes(r));

  if (!permitted) {
    return <Navigate to="/" replace />;
  }

  return <>{children}</>;
}
