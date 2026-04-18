import { useEffect, useMemo, useState } from "react";
import { useForm, type FieldValues } from "react-hook-form";
import {
  BookOpen,
  ClipboardList,
  Loader2,
  Save,
  GraduationCap,
} from "lucide-react";
import { Button, DataTable, SearchInput, type Column } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { listSubjects, submitGrade } from "@/services/academicService";
import { listStudents } from "@/services/studentService";
import { listBatches, listDepartments } from "@/services/referenceService";
import type { Batch, Department, Student, Subject } from "@/types";
import { cn } from "@/utils";

const ACADEMIC_YEAR = "2025-2026";

interface RowForm {
  midterm?: string;
  final?: string;
}

export default function GradeEntry() {
  const [departments, setDepartments] = useState<Department[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [deptId, setDeptId] = useState("");
  const [batchId, setBatchId] = useState("");
  const [stage, setStage] = useState(1);
  const [nameSearch, setNameSearch] = useState("");
  const [debouncedName, setDebouncedName] = useState("");

  const [students, setStudents] = useState<Student[]>([]);
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [subjectId, setSubjectId] = useState("");
  const [loadingMeta, setLoadingMeta] = useState(true);
  const [loadingData, setLoadingData] = useState(false);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [message, setMessage] = useState<string | null>(null);

  const { register, getValues, reset } = useForm<FieldValues>({
    defaultValues: {},
  });

  useEffect(() => {
    const t = setTimeout(() => setDebouncedName(nameSearch), 350);
    return () => clearTimeout(t);
  }, [nameSearch]);

  useEffect(() => {
    let cancelled = false;
    async function load() {
      try {
        const [d, b] = await Promise.all([listDepartments(), listBatches()]);
        if (!cancelled) {
          setDepartments(d);
          setBatches(b);
        }
      } finally {
        if (!cancelled) setLoadingMeta(false);
      }
    }
    void load();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (!deptId || stage < 1) {
      setSubjects([]);
      setSubjectId("");
      return;
    }
    let cancelled = false;
    async function run() {
      try {
        const subs = await listSubjects(deptId, stage);
        if (!cancelled) {
          setSubjects(subs);
          setSubjectId((prev) => {
            if (prev && subs.some((s) => s.id === prev)) return prev;
            return subs[0]?.id ?? "";
          });
        }
      } catch {
        if (!cancelled) {
          setSubjects([]);
          setSubjectId("");
        }
      }
    }
    void run();
    return () => {
      cancelled = true;
    };
  }, [deptId, stage]);

  useEffect(() => {
    if (!deptId) {
      setStudents([]);
      return;
    }
    let cancelled = false;
    async function run() {
      try {
        setLoadingData(true);
        const res = await listStudents({
          page_size: 100,
          department_id: deptId,
          batch_id: batchId || undefined,
          stage,
          name_search: debouncedName.trim() || undefined,
        });
        if (!cancelled) {
          setStudents(res.items ?? []);
          const defaults: Record<string, RowForm> = {};
          (res.items ?? []).forEach((s) => {
            defaults[s.id] = { midterm: "", final: "" };
          });
          reset(defaults as FieldValues);
        }
      } catch {
        if (!cancelled) setStudents([]);
      } finally {
        if (!cancelled) setLoadingData(false);
      }
    }
    void run();
    return () => {
      cancelled = true;
    };
  }, [deptId, batchId, stage, debouncedName, reset]);

  const selectedSubject = useMemo(
    () => subjects.find((s) => s.id === subjectId),
    [subjects, subjectId]
  );

  async function saveRow(student: Student) {
    if (!subjectId) {
      setMessage("يرجى اختيار المادة أولاً.");
      return;
    }
    const row = getValues(student.id) as RowForm | undefined;
    const mid = row?.midterm?.trim() ?? "";
    const fin = row?.final?.trim() ?? "";
    if (mid === "" || fin === "") {
      setMessage("أدخل درجة النصفي والنهائي للطالب: " + student.full_name);
      return;
    }
    const midNum = Number(mid);
    const finNum = Number(fin);
    if (Number.isNaN(midNum) || midNum < 0 || midNum > 40) {
      setMessage("درجة النصفي يجب أن تكون بين 0 و 40.");
      return;
    }
    if (Number.isNaN(finNum) || finNum < 0 || finNum > 60) {
      setMessage("درجة النهائي يجب أن تكون بين 0 و 60.");
      return;
    }

    setSavingId(student.id);
    setMessage(null);
    try {
      await submitGrade({
        student_id: student.id,
        subject_id: subjectId,
        midterm_score: mid,
        final_score: fin,
        academic_year: ACADEMIC_YEAR,
      });
      setMessage("تم حفظ درجات: " + student.full_name);
    } catch (e) {
      setMessage(getErrorMessage(e));
    } finally {
      setSavingId(null);
    }
  }

  const columns: Column<Student>[] = [
    {
      key: "full_name",
      header: "الطالب",
      render: (s) => (
        <div className="flex items-center gap-2">
          <div className="w-8 h-8 rounded-full bg-navy-100 text-navy-700 flex items-center justify-center text-xs font-bold">
            {s.full_name.charAt(0)}
          </div>
          <span className="font-medium text-gray-900">{s.full_name}</span>
        </div>
      ),
    },
    {
      key: "mid",
      header: "نصفي (0–40)",
      render: (s) => (
        <input
          dir="ltr"
          className="w-24 rounded-lg border border-gray-300 px-2 py-1.5 text-sm"
          {...register(`${s.id}.midterm` as const)}
        />
      ),
    },
    {
      key: "fin",
      header: "نهائي (0–60)",
      render: (s) => (
        <input
          dir="ltr"
          className="w-24 rounded-lg border border-gray-300 px-2 py-1.5 text-sm"
          {...register(`${s.id}.final` as const)}
        />
      ),
    },
    {
      key: "actions",
      header: "إجراء",
      render: (s) => (
        <Button
          type="button"
          size="sm"
          isLoading={savingId === s.id}
          onClick={() => void saveRow(s)}
          className="gap-1"
        >
          <Save size={16} />
          حفظ
        </Button>
      ),
    },
  ];

  return (
    <div className="space-y-6 max-w-6xl mx-auto">
      <div className="flex items-start gap-3">
        <div className="w-11 h-11 rounded-xl bg-navy-100 flex items-center justify-center shrink-0">
          <ClipboardList className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">إدخال الدرجات</h1>
          <p className="text-sm text-gray-500">
            اختر القسم والمرحلة والمادة، ثم أدخل درجات الطلاب. السنة الأكاديمية الافتراضية:{" "}
            {ACADEMIC_YEAR}
          </p>
        </div>
      </div>

      {message && (
        <div
          className={cn(
            "rounded-lg border px-4 py-2 text-sm",
            message.startsWith("تم")
              ? "bg-emerald-50 text-emerald-900 border-emerald-200"
              : "bg-amber-50 text-amber-900 border-amber-200"
          )}
        >
          {message}
        </div>
      )}

      <div className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 space-y-4">
        {loadingMeta ? (
          <div className="flex items-center gap-2 text-gray-500 text-sm">
            <Loader2 className="animate-spin" size={18} />
            جاري التحميل...
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
            <label className="block text-sm">
              <span className="font-semibold text-gray-700">القسم</span>
              <select
                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm bg-white"
                value={deptId}
                onChange={(e) => setDeptId(e.target.value)}
              >
                <option value="">— اختر القسم —</option>
                {departments.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.name}
                  </option>
                ))}
              </select>
            </label>
            <label className="block text-sm">
              <span className="font-semibold text-gray-700">الدفعة (اختياري)</span>
              <select
                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm bg-white"
                value={batchId}
                onChange={(e) => setBatchId(e.target.value)}
              >
                <option value="">كل الدفعات</option>
                {batches.map((b) => (
                  <option key={b.id} value={b.id}>
                    {b.year}
                  </option>
                ))}
              </select>
            </label>
            <label className="block text-sm">
              <span className="font-semibold text-gray-700">المرحلة</span>
              <select
                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm bg-white"
                value={stage}
                onChange={(e) => setStage(Number(e.target.value))}
              >
                {[1, 2, 3, 4, 5, 6, 7, 8].map((n) => (
                  <option key={n} value={n}>
                    المرحلة {n}
                  </option>
                ))}
              </select>
            </label>
            <label className="block text-sm">
              <span className="font-semibold text-gray-700">المادة</span>
              <select
                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm bg-white"
                value={subjectId}
                onChange={(e) => setSubjectId(e.target.value)}
                disabled={!subjects.length}
              >
                {subjects.length === 0 ? (
                  <option value="">لا توجد مواد</option>
                ) : (
                  subjects.map((sub) => (
                    <option key={sub.id} value={sub.id}>
                      {sub.name} ({sub.code})
                    </option>
                  ))
                )}
              </select>
            </label>
          </div>
        )}

        {selectedSubject && (
          <div className="flex items-center gap-2 text-sm text-gray-600 bg-gray-50 rounded-lg px-3 py-2 border border-gray-100">
            <BookOpen size={16} />
            <span>
              المادة المختارة: <strong>{selectedSubject.name}</strong> — الوحدات:{" "}
              {selectedSubject.units}
            </span>
          </div>
        )}

        <SearchInput
          value={nameSearch}
          onChange={setNameSearch}
          placeholder="تضييق قائمة الطلاب بالاسم..."
          className="max-w-md"
        />
      </div>

      <DataTable
        columns={columns}
        data={students}
        keyExtractor={(s) => s.id}
        isLoading={loadingData}
        emptyMessage={
          deptId
            ? "لا يوجد طلاب مطابقون للمعايير"
            : "اختر القسم لعرض الطلاب"
        }
        emptyIcon={<GraduationCap className="mx-auto opacity-40" size={40} />}
      />
    </div>
  );
}
