import {
  GraduationCap,
  Users,
  Wallet,
  TrendingUp,
  ArrowUpLeft,
  Activity,
  type LucideIcon,
} from "lucide-react";
import { useAuth } from "@/contexts/AuthContext";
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

function StatCard({ title, value, change, changeType = "neutral", icon: Icon, color, delay = 0 }: StatCardProps) {
  return (
    <div className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 card-hover animate-fade-in" style={{ animationDelay: `${delay}ms` }}>
      <div className="flex items-start justify-between">
        <div className="space-y-2">
          <p className="text-sm text-gray-500 font-medium">{title}</p>
          <p className="text-2xl font-bold text-gray-900">{value}</p>
          {change && (
            <div className={cn(
              "inline-flex items-center gap-1 text-xs font-medium px-2 py-0.5 rounded-full",
              changeType === "positive" && "bg-emerald-50 text-emerald-700",
              changeType === "negative" && "bg-red-50 text-red-700",
              changeType === "neutral" && "bg-gray-50 text-gray-600"
            )}>
              {changeType === "positive" && <ArrowUpLeft size={12} className="rotate-90" />}
              {change}
            </div>
          )}
        </div>
        <div className={cn("w-11 h-11 rounded-xl flex items-center justify-center shrink-0", color)}>
          <Icon size={22} />
        </div>
      </div>
    </div>
  );
}

export default function DashboardPage() {
  const { user } = useAuth();

  const stats: StatCardProps[] = [
    { title: "إجمالي الطلاب", value: "٢,٤٥٦", change: "+١٢%", changeType: "positive", icon: GraduationCap, color: "bg-blue-100 text-blue-700", delay: 0 },
    { title: "الموظفين", value: "١٨٤", change: "+٣ جدد", changeType: "positive", icon: Users, color: "bg-violet-100 text-violet-700", delay: 50 },
    { title: "الإيرادات", value: "٤٥,٠٠٠$", change: "+٨%", changeType: "positive", icon: Wallet, color: "bg-emerald-100 text-emerald-700", delay: 100 },
    { title: "نسبة النجاح", value: "٩٢%", change: "مستقر", changeType: "neutral", icon: TrendingUp, color: "bg-amber-100 text-amber-700", delay: 150 },
  ];

  return (
    <div className="space-y-6">
      <div className="animate-fade-in">
        <h1 className="text-2xl font-bold text-navy-900">مرحباً، {user?.username ?? "مستخدم"} 👋</h1>
        <p className="text-gray-500 mt-1">إليك نظرة عامة على أداء الجامعة اليوم</p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {stats.map((stat) => <StatCard key={stat.title} {...stat} />)}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white rounded-xl border border-gray-100 shadow-sm p-6 animate-fade-in" style={{ animationDelay: "200ms" }}>
          <div className="flex items-center gap-2 mb-4">
            <Activity size={20} className="text-navy-700" />
            <h3 className="text-base font-bold text-navy-900">آخر النشاطات</h3>
          </div>
          <div className="space-y-3">
            {["تم تسجيل طالب جديد في قسم الهندسة", "تم تحديث درجات المرحلة الثالثة", "تم معالجة دفعة مالية جديدة", "تم ترقية ٢٤ طالب للمرحلة التالية"].map((a, i) => (
              <div key={i} className="flex items-center gap-3 py-2 border-b border-gray-50 last:border-0">
                <div className="w-2 h-2 rounded-full bg-navy-500 shrink-0" />
                <p className="text-sm text-gray-600">{a}</p>
              </div>
            ))}
          </div>
        </div>

        <div className="bg-white rounded-xl border border-gray-100 shadow-sm p-6 animate-fade-in" style={{ animationDelay: "250ms" }}>
          <div className="flex items-center gap-2 mb-4">
            <TrendingUp size={20} className="text-navy-700" />
            <h3 className="text-base font-bold text-navy-900">إحصائيات سريعة</h3>
          </div>
          <div className="space-y-4">
            {[{ label: "الطلاب النشطين", value: "٢,١٢٠", pct: 86 }, { label: "نسبة الحضور", value: "٩٤%", pct: 94 }, { label: "المدفوعات المكتملة", value: "٧٨%", pct: 78 }, { label: "تقييم الأداء", value: "٤.٢/٥", pct: 84 }].map((item, i) => (
              <div key={i}>
                <div className="flex items-center justify-between mb-1.5">
                  <span className="text-sm text-gray-600">{item.label}</span>
                  <span className="text-sm font-semibold text-gray-800">{item.value}</span>
                </div>
                <div className="h-2 bg-gray-100 rounded-full overflow-hidden">
                  <div className="h-full bg-gradient-to-l from-navy-700 to-navy-500 rounded-full transition-all duration-700" style={{ width: `${item.pct}%` }} />
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
