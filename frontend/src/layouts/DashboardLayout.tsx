// =============================================================================
// ShaabUni — Dashboard Layout
// Professional RTL dashboard with collapsible sidebar and top header.
// Sidebar is on the RIGHT side (RTL default).
// =============================================================================

import { useState } from "react";
import { Outlet, NavLink, useLocation } from "react-router-dom";
import {
  LayoutDashboard,
  GraduationCap,
  Settings,
  LogOut,
  Menu,
  X,
  ChevronLeft,
  Bell,
  UserPlus,
  ClipboardList,
  FileText,
  BookOpen,
  ArrowUpCircle,
  Calculator,
  BadgePercent,
  UserCog,
} from "lucide-react";
import { useAuth } from "@/contexts/AuthContext";
import { cn, getInitials } from "@/utils";
import type { NavItem } from "@/types";

// ---------------------------------------------------------------------------
// Navigation Items
// ---------------------------------------------------------------------------

const navItems: NavItem[] = [
  { label: "لوحة التحكم", path: "/", icon: LayoutDashboard },
  { label: "الطلاب", path: "/students", icon: GraduationCap },
  {
    label: "تسجيل طالب",
    path: "/enrollment",
    icon: UserPlus,
    roles: ["super_admin", "accountant"],
  },
  {
    label: "إدخال الدرجات",
    path: "/academic/grades",
    icon: ClipboardList,
    roles: ["super_admin", "professor"],
  },
  {
    label: "المواد",
    path: "/academic/subjects",
    icon: BookOpen,
    roles: ["super_admin", "professor"],
  },
  {
    label: "ترفيع الطلاب",
    path: "/academic/promotions",
    icon: ArrowUpCircle,
    roles: ["super_admin"],
  },
  {
    label: "الفواتير",
    path: "/financial/invoices",
    icon: FileText,
    roles: ["super_admin", "accountant"],
  },
  {
    label: "الأقساط",
    path: "/financial/tuitions",
    icon: Calculator,
    roles: ["super_admin", "accountant"],
  },
  {
    label: "الخصومات",
    path: "/financial/discounts",
    icon: BadgePercent,
    roles: ["super_admin", "accountant"],
  },
  {
    label: "توظيف موظف",
    path: "/admin/hire",
    icon: UserCog,
    roles: ["super_admin"],
  },
  { label: "الإعدادات", path: "/settings", icon: Settings },
];

// ---------------------------------------------------------------------------
// Layout Component
// ---------------------------------------------------------------------------

export default function DashboardLayout() {
  const { user, logout } = useAuth();
  const location = useLocation();
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const visibleNav = navItems.filter((item) => {
    if (!item.roles?.length) return true;
    return user?.roles?.some((r) => item.roles?.includes(r)) ?? false;
  });

  // Prefer the longest matching path for nested routes.
  const sortedForTitle = [...navItems].sort((a, b) => b.path.length - a.path.length);
  const currentPageTitle =
    sortedForTitle.find((item) =>
      item.path === "/"
        ? location.pathname === "/"
        : location.pathname.startsWith(item.path)
    )?.label ?? "لوحة التحكم";

  return (
    <div className="flex h-screen bg-gray-50 overflow-hidden">
      {/* ================================================================= */}
      {/* Mobile Overlay */}
      {/* ================================================================= */}
      {mobileMenuOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/30 backdrop-blur-sm md:hidden animate-fade-in"
          onClick={() => setMobileMenuOpen(false)}
          aria-hidden="true"
        />
      )}

      {/* ================================================================= */}
      {/* Sidebar (Right side in RTL — rendered first in DOM, flexed right) */}
      {/* ================================================================= */}
      <aside
        className={cn(
          "fixed md:relative z-50 h-full flex flex-col bg-navy-900 text-white transition-all duration-300 ease-in-out",
          // Desktop: collapsible width
          sidebarCollapsed ? "md:w-20" : "md:w-64",
          // Mobile: slide-in from right (RTL)
          mobileMenuOpen
            ? "w-72 translate-x-0"
            : "w-72 translate-x-full md:translate-x-0",
          // In RTL, the sidebar should be on the right
          "right-0 md:right-auto"
        )}
      >
        {/* ---------- Logo / Brand ---------- */}
        <div
          className={cn(
            "flex items-center h-16 px-4 border-b border-white/10 shrink-0",
            sidebarCollapsed ? "justify-center" : "gap-3"
          )}
        >
          {/* University emblem placeholder */}
          <div className="w-9 h-9 rounded-lg bg-gold-400 flex items-center justify-center shrink-0">
            <span className="text-navy-950 font-black text-sm">ش</span>
          </div>

          {!sidebarCollapsed && (
            <div className="overflow-hidden">
              <h1 className="text-base font-bold whitespace-nowrap leading-tight">
                جامعة شعب
              </h1>
              <p className="text-[10px] text-navy-300 whitespace-nowrap">
                نظام إدارة الجامعة
              </p>
            </div>
          )}

          {/* Mobile close button */}
          <button
            onClick={() => setMobileMenuOpen(false)}
            className="md:hidden mr-auto p-1.5 rounded-lg hover:bg-white/10 transition-colors"
            aria-label="إغلاق القائمة"
          >
            <X size={18} />
          </button>
        </div>

        {/* ---------- Navigation ---------- */}
        <nav className="flex-1 py-4 px-3 space-y-1 overflow-y-auto">
          {visibleNav.map((item) => {
            const Icon = item.icon;
            const isActive =
              item.path === "/"
                ? location.pathname === "/"
                : location.pathname.startsWith(item.path);

            return (
              <NavLink
                key={item.path}
                to={item.path}
                onClick={() => setMobileMenuOpen(false)}
                className={cn(
                  "flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-all duration-200",
                  isActive
                    ? "bg-white/15 text-white shadow-sm"
                    : "text-navy-200 hover:bg-white/8 hover:text-white",
                  sidebarCollapsed && "justify-center px-2"
                )}
                title={sidebarCollapsed ? item.label : undefined}
              >
                <Icon size={20} className="shrink-0" />
                {!sidebarCollapsed && <span>{item.label}</span>}
              </NavLink>
            );
          })}
        </nav>

        {/* ---------- Collapse Toggle (Desktop) ---------- */}
        <div className="hidden md:flex px-3 py-3 border-t border-white/10">
          <button
            onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
            className={cn(
              "w-full flex items-center gap-2 px-3 py-2 rounded-lg text-sm text-navy-300 hover:bg-white/8 hover:text-white transition-all duration-200",
              sidebarCollapsed && "justify-center"
            )}
            aria-label={sidebarCollapsed ? "توسيع القائمة" : "طي القائمة"}
          >
            <ChevronLeft
              size={18}
              className={cn(
                "transition-transform duration-300",
                sidebarCollapsed && "rotate-180"
              )}
            />
            {!sidebarCollapsed && <span>طي القائمة</span>}
          </button>
        </div>
      </aside>

      {/* ================================================================= */}
      {/* Main Content Area */}
      {/* ================================================================= */}
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        {/* ---------- Top Header ---------- */}
        <header className="h-16 bg-white border-b border-gray-200/80 flex items-center justify-between px-4 md:px-6 shrink-0 shadow-sm">
          {/* Left side: Mobile menu toggle + Page title */}
          <div className="flex items-center gap-3">
            <button
              onClick={() => setMobileMenuOpen(true)}
              className="md:hidden p-2 rounded-lg text-gray-600 hover:bg-gray-100 transition-colors"
              aria-label="فتح القائمة"
            >
              <Menu size={20} />
            </button>

            <div>
              <h2 className="text-lg font-bold text-navy-900">
                {currentPageTitle}
              </h2>
            </div>
          </div>

          {/* Right side: Notifications + User profile */}
          <div className="flex items-center gap-2">
            {/* Notifications */}
            <button
              className="relative p-2 rounded-lg text-gray-500 hover:bg-gray-100 hover:text-gray-700 transition-colors"
              aria-label="الإشعارات"
            >
              <Bell size={20} />
              <span className="absolute top-1.5 left-1.5 w-2 h-2 bg-red-500 rounded-full" />
            </button>

            {/* Divider */}
            <div className="w-px h-8 bg-gray-200 mx-1" />

            {/* User Avatar & Info */}
            <div className="flex items-center gap-3">
              <div className="hidden sm:block text-left">
                <p className="text-sm font-semibold text-gray-800 leading-tight">
                  {user?.username ?? "مستخدم"}
                </p>
                <p className="text-[11px] text-gray-500 leading-tight">
                  {user?.roles?.[0] ?? "مستخدم"}
                </p>
              </div>

              {/* Avatar */}
              <div className="w-9 h-9 rounded-full bg-gradient-to-br from-navy-700 to-navy-900 flex items-center justify-center text-white text-xs font-bold shadow-sm">
                {getInitials(user?.username ?? "م")}
              </div>

              {/* Logout */}
              <button
                onClick={logout}
                className="p-2 rounded-lg text-gray-400 hover:bg-red-50 hover:text-red-600 transition-colors"
                aria-label="تسجيل الخروج"
                title="تسجيل الخروج"
              >
                <LogOut size={18} />
              </button>
            </div>
          </div>
        </header>

        {/* ---------- Page Content ---------- */}
        <main className="flex-1 overflow-y-auto p-4 md:p-6">
          <div className="animate-fade-in">
            <Outlet />
          </div>
        </main>
      </div>
    </div>
  );
}
