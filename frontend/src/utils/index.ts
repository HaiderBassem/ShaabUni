// =============================================================================
// ShaabUni — Utility Functions
// =============================================================================

/**
 * Formats an ISO date string to a localized Arabic date.
 */
export function formatDate(dateStr: string): string {
  try {
    return new Date(dateStr).toLocaleDateString("ar-IQ", {
      year: "numeric",
      month: "long",
      day: "numeric",
    });
  } catch {
    return dateStr;
  }
}

/**
 * Formats an ISO date string to a localized Arabic date & time.
 */
export function formatDateTime(dateStr: string): string {
  try {
    return new Date(dateStr).toLocaleDateString("ar-IQ", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  } catch {
    return dateStr;
  }
}

/**
 * Returns a human-readable Arabic label for a student status.
 */
export function getStatusLabel(status: string): string {
  const map: Record<string, string> = {
    active: "نشط",
    inactive: "غير نشط",
    suspended: "موقوف",
    graduated: "متخرج",
  };
  return map[status] ?? status;
}

/**
 * Returns a Tailwind CSS color class for a given status.
 */
export function getStatusColor(status: string): string {
  const map: Record<string, string> = {
    active: "bg-emerald-100 text-emerald-800",
    inactive: "bg-gray-100 text-gray-700",
    suspended: "bg-red-100 text-red-800",
    graduated: "bg-blue-100 text-blue-800",
  };
  return map[status] ?? "bg-gray-100 text-gray-700";
}

/** Arabic label for invoice payment status. */
export function getInvoiceStatusLabel(status: string): string {
  const map: Record<string, string> = {
    unpaid: "غير مدفوعة",
    partial: "مدفوعة جزئياً",
    paid: "مدفوعة بالكامل",
    overdue: "متأخرة",
    cancelled: "ملغاة",
  };
  return map[status] ?? status;
}

export function getInvoiceStatusColor(status: string): string {
  const map: Record<string, string> = {
    unpaid: "bg-amber-100 text-amber-900",
    partial: "bg-sky-100 text-sky-900",
    paid: "bg-emerald-100 text-emerald-800",
    overdue: "bg-red-100 text-red-800",
    cancelled: "bg-gray-100 text-gray-600",
  };
  return map[status] ?? "bg-gray-100 text-gray-700";
}

/**
 * Truncates a string to a max length, appending "..." if truncated.
 */
export function truncate(str: string, maxLength: number): string {
  if (str.length <= maxLength) return str;
  return str.slice(0, maxLength) + "...";
}

/**
 * Returns the first letter(s) of a name for use as avatar initials.
 */
export function getInitials(name: string): string {
  return name
    .split(" ")
    .map((part) => part.charAt(0))
    .slice(0, 2)
    .join("");
}

/**
 * Combines class names, filtering out falsy values.
 */
export function cn(...classes: (string | false | null | undefined)[]): string {
  return classes.filter(Boolean).join(" ");
}
