import { useEffect, useState } from "react";
import { UserCog } from "lucide-react";
import { Button } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { hireEmployee } from "@/services/identityService";
import { listDepartments } from "@/services/referenceService";
import type { Department } from "@/types";

export default function HireEmployeePage() {
  const [departments, setDepartments] = useState<Department[]>([]);
  const [departmentId, setDepartmentId] = useState("");
  const [fullName, setFullName] = useState("");
  const [jobTitle, setJobTitle] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [roleId, setRoleId] = useState("");
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  useEffect(() => {
    async function bootstrap() {
      try {
        const deps = await listDepartments();
        setDepartments(deps);
        const dep = deps[0];
        if (dep) setDepartmentId(dep.id);
      } catch (e) {
        setError(getErrorMessage(e));
      } finally {
        setLoading(false);
      }
    }
    void bootstrap();
  }, []);

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    try {
      const res = await hireEmployee({
        department_id: departmentId,
        full_name: fullName.trim(),
        job_title: jobTitle.trim(),
        username: username.trim(),
        password: password,
        role_id: roleId.trim(),
      });
      setSuccess(`تم التوظيف بنجاح. User ID: ${res.user_id}`);
      setFullName("");
      setJobTitle("");
      setUsername("");
      setPassword("");
      setRoleId("");
    } catch (err) {
      setError(getErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div className="flex items-center gap-3">
        <div className="w-11 h-11 rounded-xl bg-navy-100 flex items-center justify-center">
          <UserCog className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">توظيف موظف</h1>
          <p className="text-sm text-gray-500">إنشاء موظف + حساب دخول + ربط الدور في عملية واحدة.</p>
        </div>
      </div>

      <form onSubmit={onSubmit} className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 space-y-4">
        <label className="block text-sm">
          <span className="font-semibold text-gray-700">القسم</span>
          <select className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={departmentId} onChange={(e) => setDepartmentId(e.target.value)} required disabled={loading}>
            <option value="">اختر القسم</option>
            {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
          </select>
        </label>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <input className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="الاسم الكامل" value={fullName} onChange={(e) => setFullName(e.target.value)} required />
          <input className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="المسمى الوظيفي" value={jobTitle} onChange={(e) => setJobTitle(e.target.value)} required />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <input dir="ltr" className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="username" value={username} onChange={(e) => setUsername(e.target.value)} required />
          <input dir="ltr" type="password" className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="password (min 6)" value={password} onChange={(e) => setPassword(e.target.value)} minLength={6} required />
        </div>

        <label className="block text-sm">
          <span className="font-semibold text-gray-700">Role UUID</span>
          <input dir="ltr" className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="مثال: public_id لـ super_admin" value={roleId} onChange={(e) => setRoleId(e.target.value)} required />
        </label>

        {error && <p className="text-sm text-red-600">{error}</p>}
        {success && <p className="text-sm text-emerald-700">{success}</p>}

        <Button type="submit" isLoading={submitting} disabled={loading}>
          تنفيذ التوظيف
        </Button>
      </form>
    </div>
  );
}
