import { useEffect, useState } from "react";
import { Calculator } from "lucide-react";
import { Button } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { setupTuition } from "@/services/financialService";
import { listDepartments, tuitionPreview } from "@/services/referenceService";
import type { Department } from "@/types";

export default function TuitionsPage() {
  const [departments, setDepartments] = useState<Department[]>([]);
  const [departmentId, setDepartmentId] = useState("");
  const [stage, setStage] = useState(1);
  const [year, setYear] = useState("2025-2026");
  const [amount, setAmount] = useState("");
  const [preview, setPreview] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    async function bootstrap() {
      try {
        const deps = await listDepartments();
        setDepartments(deps);
        const dep = deps[0];
        if (dep) setDepartmentId(dep.id);
      } catch (e) {
        setError(getErrorMessage(e));
      }
    }
    void bootstrap();
  }, []);

  async function handlePreview() {
    if (!departmentId) return;
    try {
      setError(null);
      const data = await tuitionPreview({
        department_id: departmentId,
        stage,
        academic_year: year,
      });
      setPreview(data.base_amount);
    } catch (e) {
      setError(getErrorMessage(e));
    }
  }

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    try {
      const res = await setupTuition({
        department_id: departmentId,
        stage_number: stage,
        academic_year: year.trim(),
        base_amount: amount.trim(),
      });
      setSuccess(res.message ?? "تم إعداد القسط بنجاح");
      setPreview(amount.trim());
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
          <Calculator className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">إعداد الأقساط</h1>
          <p className="text-sm text-gray-500">تحديد القسط الأساسي لكل قسم ومرحلة وسنة أكاديمية.</p>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <label className="text-sm">
            <span className="font-semibold text-gray-700">القسم</span>
            <select className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={departmentId} onChange={(e) => setDepartmentId(e.target.value)} required>
              <option value="">اختر القسم</option>
              {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
          </label>
          <label className="text-sm">
            <span className="font-semibold text-gray-700">المرحلة</span>
            <input type="number" min={1} className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={stage} onChange={(e) => setStage(Number(e.target.value) || 1)} required />
          </label>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <label className="text-sm">
            <span className="font-semibold text-gray-700">السنة الأكاديمية</span>
            <input dir="ltr" className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={year} onChange={(e) => setYear(e.target.value)} placeholder="2025-2026" required />
          </label>
          <label className="text-sm">
            <span className="font-semibold text-gray-700">القسط الأساسي</span>
            <input dir="ltr" className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={amount} onChange={(e) => setAmount(e.target.value)} placeholder="1500000.00" required />
          </label>
        </div>

        <div className="flex gap-2">
          <Button type="button" variant="secondary" onClick={() => void handlePreview()}>
            جلب القيمة الحالية
          </Button>
          <Button type="submit" isLoading={submitting}>
            حفظ القسط
          </Button>
        </div>

        {preview && <p className="text-sm text-gray-700">القيمة الحالية/المحفوظة: <span dir="ltr" className="font-semibold">{preview}</span></p>}
        {error && <p className="text-sm text-red-600">{error}</p>}
        {success && <p className="text-sm text-emerald-700">{success}</p>}
      </form>
    </div>
  );
}
