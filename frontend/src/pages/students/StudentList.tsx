import { useCallback, useEffect, useState } from "react";
import {
  ChevronLeft,
  ChevronRight,
  GraduationCap,
  Users,
  Filter,
} from "lucide-react";
import { Button, DataTable, SearchInput, StatCard, type Column } from "@/components";
import { listStudents } from "@/services/studentService";
import { listBatches, listDepartments } from "@/services/referenceService";
import type { Batch, Department, Student } from "@/types";
import { cn, getStatusColor, getStatusLabel } from "@/utils";

const PAGE_SIZE = 20;

export default function StudentList() {
  const [students, setStudents] = useState<Student[]>([]);
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);

  const [departments, setDepartments] = useState<Department[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [deptFilter, setDeptFilter] = useState("");
  const [batchFilter, setBatchFilter] = useState("");
  const [stageFilter, setStageFilter] = useState("");
  const [nameSearch, setNameSearch] = useState("");
  const [debouncedName, setDebouncedName] = useState("");

  useEffect(() => {
    const t = setTimeout(() => setDebouncedName(nameSearch), 400);
    return () => clearTimeout(t);
  }, [nameSearch]);

  useEffect(() => {
    let cancelled = false;
    async function meta() {
      try {
        const [d, b] = await Promise.all([listDepartments(), listBatches()]);
        if (!cancelled) {
          setDepartments(d);
          setBatches(b);
        }
      } catch {
        /* optional lookups */
      }
    }
    void meta();
    return () => {
      cancelled = true;
    };
  }, []);

  const fetchPage = useCallback(
    async (mode: "reset" | "more") => {
      try {
        if (mode === "reset") {
          setLoading(true);
          setCursor(undefined);
        } else {
          setLoadingMore(true);
        }

        const res = await listStudents({
          cursor: mode === "more" ? cursor : undefined,
          page_size: PAGE_SIZE,
          department_id: deptFilter || undefined,
          batch_id: batchFilter || undefined,
          name_search: debouncedName.trim() || undefined,
          stage: stageFilter ? Number(stageFilter) : undefined,
        });

        if (mode === "reset") {
          setStudents(res.items ?? []);
        } else {
          setStudents((prev) => [...prev, ...(res.items ?? [])]);
        }
        setHasMore(res.has_more);
        if (res.has_more && res.next_cursor) {
          setCursor(res.next_cursor);
        } else {
          setCursor(undefined);
        }
      } catch {
        if (mode === "reset") setStudents([]);
      } finally {
        setLoading(false);
        setLoadingMore(false);
      }
    },
    [deptFilter, batchFilter, debouncedName, stageFilter, cursor]
  );

  useEffect(() => {
    void fetchPage("reset");
    // eslint-disable-next-line react-hooks/exhaustive-deps -- intentional: refetch when filters change, not when cursor alone changes
  }, [deptFilter, batchFilter, debouncedName, stageFilter]);

  const columns: Column<Student>[] = [
    {
      key: "full_name",
      header: "الاسم الكامل",
      render: (s) => (
        <div className="flex items-center gap-2">
          <div className="w-8 h-8 rounded-full bg-navy-100 text-navy-700 flex items-center justify-center text-xs font-bold">
            {s.full_name.charAt(0)}
          </div>
          <span className="font-medium text-gray-900">{s.full_name}</span>
        </div>
      ),
    },
    { key: "department_name", header: "القسم" },
    {
      key: "current_stage",
      header: "المرحلة",
      render: (s) => (
        <span className="font-medium">المرحلة {s.current_stage}</span>
      ),
    },
    { key: "batch_year", header: "سنة الدفعة" },
    {
      key: "status",
      header: "الحالة",
      render: (s) => (
        <span
          className={cn(
            "px-2.5 py-1 rounded-full text-xs font-medium",
            getStatusColor(s.status)
          )}
        >
          {getStatusLabel(s.status)}
        </span>
      ),
    },
  ];

  const activeCount = students.filter((s) => s.status === "active").length;

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div className="flex items-center gap-3">
          <div className="w-11 h-11 rounded-xl bg-navy-100 flex items-center justify-center">
            <GraduationCap size={24} className="text-navy-700" />
          </div>
          <div>
            <h1 className="text-xl font-bold text-navy-900">سجل الطلاب</h1>
            <p className="text-sm text-gray-500">
              استعراض الطلاب مع التصفية والبحث وترقيم الصفحات.
            </p>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
        <StatCard
          title="عدد السجلات المعروضة"
          value={String(students.length)}
          icon={Users}
          color="bg-navy-100 text-navy-700"
          delay={0}
        />
        <StatCard
          title="طلاب بحالة «نشط» ضمن العرض"
          value={String(activeCount)}
          icon={GraduationCap}
          color="bg-emerald-100 text-emerald-700"
          delay={80}
        />
        <StatCard
          title="حالة التحميل"
          value={loading ? "جاري التحميل" : "مكتمل"}
          icon={Filter}
          color="bg-amber-100 text-amber-800"
          delay={160}
        />
      </div>

      <div className="flex flex-col lg:flex-row gap-4">
        <div className="flex-1 min-w-0">
          <SearchInput
            id="student-search"
            value={nameSearch}
            onChange={setNameSearch}
            placeholder="البحث بالاسم..."
            className="max-w-md"
          />
        </div>
        <div className="flex flex-wrap gap-3">
          <select
            className="rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm min-w-[160px]"
            value={deptFilter}
            onChange={(e) => setDeptFilter(e.target.value)}
            aria-label="تصفية القسم"
          >
            <option value="">كل الأقسام</option>
            {departments.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name}
              </option>
            ))}
          </select>
          <select
            className="rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm min-w-[140px]"
            value={batchFilter}
            onChange={(e) => setBatchFilter(e.target.value)}
            aria-label="تصفية الدفعة"
          >
            <option value="">كل الدفعات</option>
            {batches.map((b) => (
              <option key={b.id} value={b.id}>
                {b.year}
              </option>
            ))}
          </select>
          <select
            className="rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm min-w-[140px]"
            value={stageFilter}
            onChange={(e) => setStageFilter(e.target.value)}
            aria-label="تصفية المرحلة"
          >
            <option value="">كل المراحل</option>
            {[1, 2, 3, 4, 5, 6, 7, 8].map((n) => (
              <option key={n} value={n}>
                المرحلة {n}
              </option>
            ))}
          </select>
        </div>
      </div>

      <DataTable
        columns={columns}
        data={students}
        keyExtractor={(s) => s.id}
        isLoading={loading}
        emptyMessage="لا توجد نتائج مطابقة للمعايير المحددة"
        emptyIcon={<Users className="mx-auto opacity-40" size={40} />}
        footer={
          hasMore ? (
            <div className="flex justify-center py-1">
              <Button
                type="button"
                variant="secondary"
                size="sm"
                isLoading={loadingMore}
                onClick={() => void fetchPage("more")}
                className="gap-2"
              >
                <ChevronRight size={16} />
                تحميل المزيد
                <ChevronLeft size={16} />
              </Button>
            </div>
          ) : null
        }
      />
    </div>
  );
}
