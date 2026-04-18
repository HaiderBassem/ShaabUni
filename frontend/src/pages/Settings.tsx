import { Settings as SettingsIcon, User, Shield, Bell } from "lucide-react";
import { useAuth } from "@/contexts/AuthContext";

export default function SettingsPage() {
  const { user } = useAuth();

  const sections = [
    { icon: User, title: "معلومات الحساب", desc: "اسم المستخدم والبريد الإلكتروني", items: [
      { label: "اسم المستخدم", value: user?.username ?? "—" },
      { label: "الدور", value: user?.roles?.[0] ?? "—" },
      {
        label: "معرف المستخدم",
        value: user?.user_id ? `${user.user_id.slice(0, 8)}…` : "—",
      },
    ]},
    { icon: Shield, title: "الأمان", desc: "كلمة المرور وإعدادات الدخول", items: [
      { label: "كلمة المرور", value: "••••••••" },
      { label: "المصادقة الثنائية", value: "غير مفعّلة" },
    ]},
    { icon: Bell, title: "الإشعارات", desc: "تفضيلات التنبيهات", items: [
      { label: "إشعارات البريد", value: "مفعّلة" },
      { label: "إشعارات النظام", value: "مفعّلة" },
    ]},
  ];

  return (
    <div className="space-y-6 max-w-3xl">
      <div className="flex items-center gap-3">
        <div className="w-10 h-10 rounded-xl bg-navy-100 flex items-center justify-center">
          <SettingsIcon size={22} className="text-navy-700" />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">الإعدادات</h1>
          <p className="text-sm text-gray-500">إدارة حسابك وتفضيلاتك</p>
        </div>
      </div>

      {sections.map((section, i) => {
        const Icon = section.icon;
        return (
          <div key={i} className="bg-white rounded-xl border border-gray-100 shadow-sm overflow-hidden animate-fade-in" style={{ animationDelay: `${i * 80}ms` }}>
            <div className="px-6 py-4 border-b border-gray-50 flex items-center gap-3">
              <Icon size={18} className="text-navy-600" />
              <div>
                <h3 className="font-semibold text-navy-900">{section.title}</h3>
                <p className="text-xs text-gray-500">{section.desc}</p>
              </div>
            </div>
            <div className="divide-y divide-gray-50">
              {section.items.map((item, j) => (
                <div key={j} className="px-6 py-3.5 flex items-center justify-between">
                  <span className="text-sm text-gray-600">{item.label}</span>
                  <span className="text-sm font-medium text-gray-800">{item.value}</span>
                </div>
              ))}
            </div>
          </div>
        );
      })}
    </div>
  );
}
