import { useEffect, useState } from "react";
import { BadgePercent } from "lucide-react";
import { Button, DataTable, type Column } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { createDiscount } from "@/services/financialService";
import {
  listBatches,
  listDepartments,
  listDiscounts,
} from "@/services/referenceService";
import type { Batch, Department, Discount } from "@/types";

type TargetType = "department" | "batch" | "student";

export default function DiscountsPage() {
  const [rows, setRows] = useState<Discount[]>([]);
  const [departments, setDepartments] = useState<Department[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [name, setName] = useState("");
  const [discountType, setDiscountType] = useState<"percentage" | "fixed_amount">("percentage");
  const [value, setValue] = useState("");
  const [targetType, setTargetType] = useState<TargetType>("department");
  const [targetId, setTargetId] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    async function bootstrap() {
      try {
        const [deps, bats, discounts] = await Promise.all([
          listDepartments(),
          listBatches(),
          listDiscounts(),
        ]);
        setDepartments(deps);
        setBatches(bats);
        setRows(discounts);
        const dep = deps[0];
        if (dep) setTargetId(dep.id);
      } catch (e) {
        setError(getErrorMessage(e));
      } finally {
        setLoading(false);
      }
    }
    void bootstrap();
  }, []);

  async function refreshDiscounts() {
    const discounts = await listDiscounts();
    setRows(discounts);
  }

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setSubmitting(true);
    setError(null);
    setSuccess(null);
    try {
      const res = await createDiscount({
        name: name.trim(),
        discount_type: discountType,
        value: value.trim(),
        target_type: targetType,
        target_id: targetId,
      });
      setSuccess(res.message ?? "تم إنشاء الخصم بنجاح");
      setName("");
      setValue("");
      await refreshDiscounts();
    } catch (err) {
      setError(getErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  }

  function renderTargetInput() {
    if (targetType === "department") {
      return (
        <select className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm" value={targetId} onChange={(e) => setTargetId(e.target.value)} required>
          <option value="">اختر القسم</option>
          {departments.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
        </select>
      );
    }
    if (targetType === "batch") {
      return (
        <select className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm" value={targetId} onChange={(e) => setTargetId(e.target.value)} required>
          <option value="">اختر الدفعة</option>
          {batches.map((b) => <option key={b.id} value={b.id}>{b.year}</option>)}
        </select>
      );
    }
    return (
      <input dir="ltr" className="mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm" value={targetId} onChange={(e) => setTargetId(e.target.value)} placeholder="Student UUID" required />
    );
  }

  const columns: Column<Discount>[] = [
    { key: "name", header: "اسم الخصم", render: (d) => d.name },
    {
      key: "type",
      header: "النوع",
      render: (d) => (d.discount_type === "percentage" ? "نسبة مئوية" : "مبلغ ثابت"),
    },
    { key: "value", header: "القيمة", render: (d) => <span dir="ltr">{d.value}</span> },
  ];

  return (
    <div className="space-y-6 max-w-6xl mx-auto">
      <div className="flex items-center gap-3">
        <div className="w-11 h-11 rounded-xl bg-navy-100 flex items-center justify-center">
          <BadgePercent className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">إدارة الخصومات</h1>
          <p className="text-sm text-gray-500">إنشاء خصومات وربطها بطالب أو قسم أو دفعة.</p>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="bg-white rounded-xl border border-gray-100 shadow-sm p-5 space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
          <input className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder="اسم الخصم" value={name} onChange={(e) => setName(e.target.value)} required />
          <select className="rounded-lg border border-gray-300 px-3 py-2 text-sm" value={discountType} onChange={(e) => setDiscountType(e.target.value as "percentage" | "fixed_amount")}>
            <option value="percentage">نسبة مئوية</option>
            <option value="fixed_amount">مبلغ ثابت</option>
          </select>
          <input dir="ltr" className="rounded-lg border border-gray-300 px-3 py-2 text-sm" placeholder={discountType === "percentage" ? "25.00" : "150000.00"} value={value} onChange={(e) => setValue(e.target.value)} required />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <select className="rounded-lg border border-gray-300 px-3 py-2 text-sm" value={targetType} onChange={(e) => setTargetType(e.target.value as TargetType)}>
            <option value="department">على قسم</option>
            <option value="batch">على دفعة</option>
            <option value="student">على طالب (UUID)</option>
          </select>
          {renderTargetInput()}
        </div>

        {error && <p className="text-sm text-red-600">{error}</p>}
        {success && <p className="text-sm text-emerald-700">{success}</p>}

        <Button type="submit" isLoading={submitting}>إنشاء الخصم</Button>
      </form>

      <DataTable
        columns={columns}
        data={rows}
        keyExtractor={(d) => d.id}
        isLoading={loading}
        emptyMessage="لا توجد خصومات حالياً"
      />
    </div>
  );
}
