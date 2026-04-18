import { useCallback, useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import {
  Banknote,
  ChevronLeft,
  ChevronRight,
  FileText,
  Receipt,
} from "lucide-react";
import { Button, DataTable, Modal, StatCard, type Column } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { listInvoices, recordPayment } from "@/services/financialService";
import type { Invoice } from "@/types";
import {
  cn,
  formatDate,
  getInvoiceStatusColor,
  getInvoiceStatusLabel,
} from "@/utils";

const PAGE_SIZE = 25;

interface PaymentFormValues {
  amount: string;
  receipt_number: string;
}

function formatMoney(value: string): string {
  const n = Number(value.replace(/,/g, ""));
  if (Number.isNaN(n)) return value;
  try {
    return n.toLocaleString("ar-IQ", { maximumFractionDigits: 2 });
  } catch {
    return value;
  }
}

export default function Invoices() {
  const [rows, setRows] = useState<Invoice[]>([]);
  const [cursor, setCursor] = useState<string | undefined>(undefined);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [statusFilter, setStatusFilter] = useState("");

  const [modalOpen, setModalOpen] = useState(false);
  const [activeInvoice, setActiveInvoice] = useState<Invoice | null>(null);
  const [formError, setFormError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<PaymentFormValues>({
    defaultValues: { amount: "", receipt_number: "" },
  });

  const fetchPage = useCallback(
    async (mode: "reset" | "more") => {
      try {
        if (mode === "reset") {
          setLoading(true);
        } else {
          setLoadingMore(true);
        }
        const res = await listInvoices({
          cursor: mode === "more" ? cursor : undefined,
          page_size: PAGE_SIZE,
          status: statusFilter || undefined,
        });
        if (mode === "reset") {
          setRows(res.items ?? []);
        } else {
          setRows((p) => [...p, ...(res.items ?? [])]);
        }
        setHasMore(res.has_more);
        if (res.has_more && res.next_cursor) {
          setCursor(res.next_cursor);
        } else {
          setCursor(undefined);
        }
      } catch {
        if (mode === "reset") setRows([]);
      } finally {
        setLoading(false);
        setLoadingMore(false);
      }
    },
    [cursor, statusFilter]
  );

  useEffect(() => {
    void fetchPage("reset");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [statusFilter]);

  function openPay(inv: Invoice) {
    setActiveInvoice(inv);
    setFormError(null);
    reset({ amount: "", receipt_number: "" });
    setModalOpen(true);
  }

  async function onPay(values: PaymentFormValues) {
    if (!activeInvoice) return;
    setFormError(null);
    try {
      await recordPayment({
        invoice_id: activeInvoice.id,
        amount: values.amount.trim(),
        receipt_number: values.receipt_number.trim(),
        payment_method: "cash",
      });
      setModalOpen(false);
      void fetchPage("reset");
    } catch (e) {
      setFormError(getErrorMessage(e));
    }
  }

  const unpaid = rows.filter((r) => r.status === "unpaid" || r.status === "partial").length;

  const columns: Column<Invoice>[] = [
    {
      key: "student",
      header: "الطالب",
      render: (inv) => (
        <div>
          <p className="font-medium text-gray-900">{inv.student_name}</p>
          <p className="text-xs text-gray-400" dir="ltr">
            {inv.student_id}
          </p>
        </div>
      ),
    },
    {
      key: "amounts",
      header: "المبالغ (د.ع.)",
      render: (inv) => (
        <div className="text-sm space-y-0.5">
          <p>
            الإجمالي: <span dir="ltr">{formatMoney(inv.total_amount)}</span>
          </p>
          <p className="text-gray-500">
            الصافي: <span dir="ltr">{formatMoney(inv.net_amount)}</span>
          </p>
        </div>
      ),
    },
    {
      key: "year",
      header: "السنة الأكاديمية",
      render: (inv) => (
        <span className="font-medium" dir="ltr">
          {inv.academic_year}
        </span>
      ),
    },
    {
      key: "status",
      header: "الحالة",
      render: (inv) => (
        <span
          className={cn(
            "px-2.5 py-1 rounded-full text-xs font-medium",
            getInvoiceStatusColor(inv.status)
          )}
        >
          {getInvoiceStatusLabel(inv.status)}
        </span>
      ),
    },
    {
      key: "created",
      header: "تاريخ الإنشاء",
      render: (inv) => (
        <span className="text-gray-600 text-sm">{formatDate(inv.created_at)}</span>
      ),
    },
    {
      key: "actions",
      header: "إجراءات",
      render: (inv) => (
        <Button
          type="button"
          size="sm"
          variant="secondary"
          disabled={inv.status === "paid" || inv.status === "cancelled"}
          onClick={() => openPay(inv)}
          className="gap-1"
        >
          <Banknote size={16} />
          تسجيل دفعة
        </Button>
      ),
    },
  ];

  return (
    <div className="space-y-6 max-w-6xl mx-auto">
      <div className="flex items-center gap-3">
        <div className="w-11 h-11 rounded-xl bg-navy-100 flex items-center justify-center">
          <FileText className="text-navy-700" size={24} />
        </div>
        <div>
          <h1 className="text-xl font-bold text-navy-900">الفواتير والتحصيل</h1>
          <p className="text-sm text-gray-500">
            عرض فواتير الأقساط وتسجيل المدفوعات مع أرقام الوصولات.
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <StatCard
          title="فواتير ضمن العرض"
          value={String(rows.length)}
          icon={FileText}
          color="bg-navy-100 text-navy-800"
        />
        <StatCard
          title="غير مكتملة الدفع"
          value={String(unpaid)}
          icon={Receipt}
          color="bg-amber-100 text-amber-900"
        />
      </div>

      <div className="flex flex-wrap gap-3 items-center">
        <label className="text-sm font-semibold text-gray-700 flex items-center gap-2">
          تصفية الحالة
          <select
            className="font-normal rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm"
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          >
            <option value="">الكل</option>
            <option value="unpaid">غير مدفوعة</option>
            <option value="partial">مدفوعة جزئياً</option>
            <option value="paid">مدفوعة بالكامل</option>
            <option value="overdue">متأخرة</option>
            <option value="cancelled">ملغاة</option>
          </select>
        </label>
      </div>

      <DataTable
        columns={columns}
        data={rows}
        keyExtractor={(r) => r.id}
        isLoading={loading}
        emptyMessage="لا توجد فواتير لعرضها"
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

      <Modal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        title="تسجيل دفعة"
        size="sm"
      >
        {activeInvoice && (
          <form className="space-y-4" onSubmit={handleSubmit(onPay)}>
            <div className="text-sm text-gray-600 space-y-1 bg-gray-50 rounded-lg p-3 border border-gray-100">
              <p>
                الطالب: <strong>{activeInvoice.student_name}</strong>
              </p>
              <p>
                المبلغ الصافي:{" "}
                <span dir="ltr" className="font-semibold">
                  {formatMoney(activeInvoice.net_amount)}
                </span>
              </p>
            </div>

            <label className="block text-sm">
              <span className="font-semibold text-gray-700">مبلغ الدفعة</span>
              <input
                dir="ltr"
                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm"
                placeholder="500000.00"
                {...register("amount", {
                  required: "المبلغ مطلوب",
                  pattern: {
                    value: /^\d+(\.\d{1,2})?$/,
                    message: "صيغة رقمية صحيحة",
                  },
                })}
              />
              {errors.amount && (
                <p className="mt-1 text-xs text-red-600">{errors.amount.message}</p>
              )}
            </label>

            <label className="block text-sm">
              <span className="font-semibold text-gray-700">رقم الوصل</span>
              <input
                dir="ltr"
                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm"
                placeholder="REC-2026-0001"
                {...register("receipt_number", {
                  required: "رقم الوصل مطلوب",
                  minLength: { value: 3, message: "رقم وصل غير صالح" },
                })}
              />
              {errors.receipt_number && (
                <p className="mt-1 text-xs text-red-600">{errors.receipt_number.message}</p>
              )}
            </label>

            {formError && (
              <p className="text-sm text-red-600 bg-red-50 border border-red-100 rounded-lg px-3 py-2">
                {formError}
              </p>
            )}

            <div className="flex justify-end gap-2 pt-2">
              <Button type="button" variant="ghost" onClick={() => setModalOpen(false)}>
                إلغاء
              </Button>
              <Button type="submit" disabled={isSubmitting}>
                اعتماد الدفعة
              </Button>
            </div>
          </form>
        )}
      </Modal>
    </div>
  );
}
