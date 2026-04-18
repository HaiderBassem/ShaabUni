import { useEffect, useState } from "react";
import { ArrowUpCircle } from "lucide-react";
import { Button } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { promoteStudents } from "@/services/academicService";
import { listBatches, listDepartments } from "@/services/referenceService";
import type { Batch, Department } from "@/types";

export default function PromotionsPage() {
  const [departments, setDepartments] = useState<Department[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [departmentId, setDepartmentId] = useState("");
  const [batchId, setBatchId] = useState("");
  const [academicYear, setAcademicYear] = useState("2025-2026");
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<string | null>(null);

  useEffect(() => {
    async function bootstrap() {
      try {
        const [deps, bats] = await Promise.all([listDepartments(), listBatches()]);
        setDepartments(deps);
        setBatches(bats);
        const dep = deps[0];
        const bat = bats[0];
        if (dep) setDepartmentId(dep.id);
        if (bat) setBatchId(bat.id);
      } catch (e) {
        setError(getErrorMessage(e));
      } finally {
        setLoading(false);
      }
    }
    void bootstrap();
  }, []);

  async function handlePromote(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setResult(null);
    try {
      const res = await promoteStudents({
        department_id: departmentId,
        batch_id: batchId,
        academic_year: academicYear.trim(),
      });
      setResult(`تمت العملية بنجاح. عدد الطلاب المرفعين: ${res.promoted_count}`);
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
          <ArrowUpCircle className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">ترفيع الطلاب</h1>
          <p className="text-sm text-gray-500">ترفيع الطلاب بين المراحل حسب القسم والدفعة والسنة.</p>
        </div>
      </div>

      <form onSubmit={handlePromote} className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <label className="text-sm">
            <span className="font-semibold text-gray-700">القسم</span>
            <select className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={departmentId} onChange={(e) => setDepartmentId(e.target.value)} required disabled={loading}>
              <option value="">اختر القسم</option>
              {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
          </label>
          <label className="text-sm">
            <span className="font-semibold text-gray-700">الدفعة</span>
            <select className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" value={batchId} onChange={(e) => setBatchId(e.target.value)} required disabled={loading}>
              <option value="">اختر الدفعة</option>
              {batches.map((b) => <option key={b.id} value={b.id}>{b.year}</option>)}
            </select>
          </label>
        </div>
        <label className="text-sm block">
          <span className="font-semibold text-gray-700">السنة الأكاديمية</span>
          <input className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2" dir="ltr" value={academicYear} onChange={(e) => setAcademicYear(e.target.value)} placeholder="2025-2026" required />
        </label>

        {error && <p className="text-sm text-red-600">{error}</p>}
        {result && <p className="text-sm text-emerald-700">{result}</p>}

        <Button type="submit" isLoading={submitting} disabled={loading}>
          تنفيذ الترفيع
        </Button>
      </form>
    </div>
  );
}
