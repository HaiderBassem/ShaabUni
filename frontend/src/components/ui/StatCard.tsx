import type { LucideIcon } from "lucide-react";
import { cn } from "@/utils";

interface StatCardProps {
  title: string;
  value: string;
  change?: string;
  changeType?: "positive" | "negative" | "neutral";
  icon: LucideIcon;
  color: string;
  delay?: number;
}

export default function StatCard({
  title,
  value,
  change,
  changeType = "neutral",
  icon: Icon,
  color,
  delay = 0,
}: StatCardProps) {
  return (
    <div
      className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 card-hover animate-fade-in"
      style={{ animationDelay: `${delay}ms` }}
    >
      <div className="flex items-start justify-between">
        <div className="space-y-2">
          <p className="text-sm text-gray-500 font-medium">{title}</p>
          <p className="text-2xl font-bold text-gray-900">{value}</p>
          {change && (
            <div
              className={cn(
                "inline-flex items-center gap-1 text-xs font-medium px-2 py-0.5 rounded-full",
                changeType === "positive" && "bg-emerald-50 text-emerald-700",
                changeType === "negative" && "bg-red-50 text-red-700",
                changeType === "neutral" && "bg-gray-50 text-gray-600"
              )}
            >
              {change}
            </div>
          )}
        </div>
        <div
          className={cn(
            "w-11 h-11 rounded-xl flex items-center justify-center shrink-0",
            color
          )}
        >
          <Icon size={22} />
        </div>
      </div>
    </div>
  );
}
