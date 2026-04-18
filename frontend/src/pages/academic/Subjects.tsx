import { useEffect, useState } from "react";
import { BookOpen, Plus } from "lucide-react";
import { Button, DataTable, type Column } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { listBatches, listDepartments } from "@/services/referenceService";
import {
  createSubject,
  listSubjects,
  type CreateSubjectRequest,
} from "@/services/academicService";
import type { Batch, Department, Subject } from "@/types";

const DEFAULT_FORM: CreateSubjectRequest = {
  department_id: "",
  batch_id: "",
  name: "",
  code: "",
  stage_number: 1,
  semester: 1,
  units: 3,
};

export default function SubjectsPage() {
  const [departments, setDepartments] = useState<Department[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [loading, setLoading] = useState(true);
  const [form, setForm] = useState<CreateSubjectRequest>(DEFAULT_FORM);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    async function bootstrap() {
      try {
        const [deps, bats] = await Promise.all([listDepartments(), listBatches()]);
        setDepartments(deps);
        setBatches(bats);
        const dep = deps[0];
        if (dep) {
          setForm((prev) => ({ ...prev, department_id: dep.id }));
          const data = await listSubjects(dep.id, 1);
          setSubjects(data);
        }
      } catch (e) {
        setError(getErrorMessage(e));
      } finally {
        setLoading(false);
      }
    }
    void bootstrap();
  }, []);

  async function refreshList(departmentId: string, stage: number) {
    try {
      const data = await listSubjects(departmentId, stage);
      setSubjects(data);
    } catch (e) {
      setError(getErrorMessage(e));
    }
  }

  async function handleCreate(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setMessage(null);
    try {
      const res = await createSubject(form);
      setMessage(res.message ?? "تم إنشاء المادة بنجاح");
      setForm((prev) => ({ ...prev, name: "", code: "", semester: 1, units: 3 }));
      await refreshList(form.department_id, form.stage_number);
    } catch (err) {
      setError(getErrorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  const columns: Column<Subject>[] = [
    { key: "name", header: "المادة", render: (s) => s.name },
    { key: "code", header: "الكود", render: (s) => <span dir="ltr">{s.code}</span> },
    { key: "stage", header: "المرحلة", render: (s) => String(s.stage_number) },
    { key: "semester", header: "الفصل", render: (s) => String(s.semester) },
    { key: "units", header: "الوحدات", render: (s) => String(s.units) },
  ];

  return (
    <div className="space-y-6 max-w-6xl mx-auto">
      <div className="flex items-center gap-3">
        <div className="w-11 h-11 rounded-xl bg-navy-100 flex items-center justify-center">
          <BookOpen className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">إدارة المواد</h1>
          <p className="text-sm text-gray-500">إضافة مواد دراسية وعرضها حسب القسم والمرحلة.</p>
        </div>
      </div>

      <form onSubmit={handleCreate} className="bg-white rounded-xl border border-gray-100 shadow-sm p-4 md:p-5 space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
          <label className="text-sm">
            <span className="font-semibold text-gray-700">القسم</span>
            <select
              className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm"
              value={form.department_id}
              onChange={(e) => {
                const departmentId = e.target.value;
                setForm((prev) => ({ ...prev, department_id: departmentId }));
                if (departmentId) void refreshList(departmentId, form.stage_number);
              }}
              required
            >
              <option value="">اختر القسم</option>
              {departments.map((d) => (
                <option key={d.id} value={d.id}>{d.name}</option>
              ))}
            </select>
          </label>

          <label className="text-sm">
            <span className="font-semibold text-gray-700">الدفعة</span>
            <select
              className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm"
              value={form.batch_id}
              onChange={(e) => setForm((prev) => ({ ...prev, batch_id: e.target.value }))}
              required
            >
              <option value="">اختر الدفعة</option>
              {batches.map((b) => (
                <option key={b.id} value={b.id}>{b.year}</option>
              ))}
            </select>
          </label>

          <label className="text-sm">
            <span className="font-semibold text-gray-700">المرحلة</span>
            <input
              type="number"
              min={1}
              className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm"
              value={form.stage_number}
              onChange={(e) => {
                const stage = Number(e.target.value) || 1;
                setForm((prev) => ({ ...prev, stage_number: stage }));
                if (form.department_id) void refreshList(form.department_id, stage);
              }}
              required
            />
          </label>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
          <input className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="اسم المادة" value={form.name} onChange={(e) => setForm((p) => ({ ...p, name: e.target.value }))} required />
          <input className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="الكود (مثال: MATH101)" value={form.code} onChange={(e) => setForm((p) => ({ ...p, code: e.target.value }))} required />
          <input type="number" min={1} max={2} className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="الفصل" value={form.semester} onChange={(e) => setForm((p) => ({ ...p, semester: Number(e.target.value) || 1 }))} required />
          <input type="number" min={1} className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="الوحدات" value={form.units} onChange={(e) => setForm((p) => ({ ...p, units: Number(e.target.value) || 1 }))} required />
        </div>

        {error && <p className="text-sm text-red-600">{error}</p>}
        {message && <p className="text-sm text-emerald-700">{message}</p>}

        <Button type="submit" isLoading={saving} className="gap-2">
          <Plus size={16} />
          إضافة مادة
        </Button>
      </form>

      <DataTable
        columns={columns}
        data={subjects}
        keyExtractor={(s) => s.id}
        isLoading={loading}
        emptyMessage="لا توجد مواد ضمن الفلتر الحالي"
      />
    </div>
  );
}
