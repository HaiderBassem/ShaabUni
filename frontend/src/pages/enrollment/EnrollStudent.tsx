import { useEffect, useMemo, useState } from "react";
import { useForm } from "react-hook-form";
import {
  Building2,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Loader2,
  UserPlus,
  Wallet,
} from "lucide-react";
import { Button } from "@/components";
import { getErrorMessage } from "@/contexts/AuthContext";
import { enrollNewStudent } from "@/services/enrollmentService";
import {
  listBatches,
  listDepartments,
  listDiscounts,
  tuitionPreview,
} from "@/services/referenceService";
import type { Batch, Department, Discount } from "@/types";
import { cn } from "@/utils";

type Step = 0 | 1 | 2;

interface FormValues {
  full_name: string;
  department_id: string;
  batch_id: string;
  current_stage: number;
  academic_year: string;
  tuition_amount: string;
  discount_id: string;
}

const defaultYear = "2025-2026";

export default function EnrollStudent() {
  const [step, setStep] = useState<Step>(0);
  const [departments, setDepartments] = useState<Department[]>([]);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [discounts, setDiscounts] = useState<Discount[]>([]);
  const [loadingRefs, setLoadingRefs] = useState(true);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [banner, setBanner] = useState<{ type: "ok" | "err"; text: string } | null>(
    null
  );

  const {
    register,
    handleSubmit,
    watch,
    trigger,
    setValue,
    formState: { errors },
  } = useForm<FormValues>({
    defaultValues: {
      full_name: "",
      department_id: "",
      batch_id: "",
      current_stage: 1,
      academic_year: defaultYear,
      tuition_amount: "",
      discount_id: "",
    },
    mode: "onBlur",
  });

  const deptId = watch("department_id");
  const stage = watch("current_stage");
  const academicYear = watch("academic_year");

  const selectedDept = useMemo(
    () => departments.find((d) => d.id === deptId),
    [departments, deptId]
  );

  const maxStage = selectedDept?.total_stages ?? 8;

  useEffect(() => {
    let cancelled = false;
    async function load() {
      try {
        setLoadingRefs(true);
        const [d, b, disc] = await Promise.all([
          listDepartments(),
          listBatches(),
          listDiscounts(),
        ]);
        if (!cancelled) {
          setDepartments(d);
          setBatches(b);
          setDiscounts(disc);
        }
      } catch {
        if (!cancelled) {
          setBanner({
            type: "err",
            text: "تعذر تحميل قوائم الأقسام أو الدفعات. تحقق من الصلاحيات والاتصال.",
          });
        }
      } finally {
        if (!cancelled) setLoadingRefs(false);
      }
    }
    void load();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (!deptId || !academicYear || stage < 1) return;
    let cancelled = false;
    async function run() {
      try {
        setPreviewLoading(true);
        const { base_amount } = await tuitionPreview({
          department_id: deptId,
          stage,
          academic_year: academicYear,
        });
        if (!cancelled && base_amount) {
          setValue("tuition_amount", base_amount, { shouldValidate: true });
        }
      } catch {
        // Tuition row may not exist yet — keep manual entry.
      } finally {
        if (!cancelled) setPreviewLoading(false);
      }
    }
    void run();
    return () => {
      cancelled = true;
    };
  }, [deptId, stage, academicYear, setValue]);

  const stepFields: Record<Step, (keyof FormValues)[]> = {
    0: ["full_name"],
    1: ["department_id", "batch_id", "current_stage"],
    2: ["academic_year", "tuition_amount"],
  };

  async function goNext() {
    const ok = await trigger(stepFields[step]);
    if (ok && step < 2) setStep((s) => (s + 1) as Step);
  }

  function goBack() {
    if (step > 0) setStep((s) => (s - 1) as Step);
  }

  async function onSubmit(values: FormValues) {
    setSubmitting(true);
    setBanner(null);
    try {
      const res = await enrollNewStudent({
        department_id: values.department_id,
        batch_id: values.batch_id,
        full_name: values.full_name.trim(),
        current_stage: values.current_stage,
        tuition_amount: values.tuition_amount.trim(),
        academic_year: values.academic_year.trim(),
        discount_id: values.discount_id || null,
      });
      setBanner({
        type: "ok",
        text: `تم التسجيل بنجاح. رقم الطالب: ${res.student_id} — رقم الفاتورة: ${res.invoice_id}`,
      });
      setStep(0);
      setValue("full_name", "");
      setValue("discount_id", "");
    } catch (e) {
      setBanner({ type: "err", text: getErrorMessage(e) });
    } finally {
      setSubmitting(false);
    }
  }

  const stepsMeta = [
    { n: 0, title: "البيانات الشخصية", icon: UserPlus },
    { n: 1, title: "البيانات الأكاديمية", icon: Building2 },
    { n: 2, title: "المالية والاعتماد", icon: Wallet },
  ];

  return (
    <div className="max-w-3xl mx-auto space-y-8">
      <div className="flex items-center gap-3">
        <div className="w-12 h-12 rounded-xl bg-navy-100 flex items-center justify-center">
          <UserPlus className="text-navy-700" size={26} />
        </div>
        <div>
          <h1 className="text-2xl font-bold text-navy-900">تسجيل طالب جديد</h1>
          <p className="text-sm text-gray-500">
            أدخل البيانات بدقة. سيتم إنشاء ملف الطالب والفاتورة الأولية تلقائياً.
          </p>
        </div>
      </div>

      {/* Step indicator */}
      <div className="flex flex-wrap items-center gap-2">
        {stepsMeta.map((s) => (
          <div
            key={s.n}
            className={cn(
              "flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium border transition-colors",
              step === s.n
                ? "bg-navy-900 text-white border-navy-900"
                : step > s.n
                  ? "bg-emerald-50 text-emerald-800 border-emerald-200"
                  : "bg-white text-gray-500 border-gray-200"
            )}
          >
            <s.icon size={16} />
            <span>{s.title}</span>
          </div>
        ))}
      </div>

      {banner && (
        <div
          className={cn(
            "rounded-xl px-4 py-3 text-sm font-medium border",
            banner.type === "ok"
              ? "bg-emerald-50 text-emerald-900 border-emerald-200"
              : "bg-red-50 text-red-800 border-red-200"
          )}
        >
          {banner.text}
        </div>
      )}

      <form
        onSubmit={handleSubmit(onSubmit)}
        className="bg-white rounded-xl border border-gray-100 shadow-sm p-6 md:p-8 space-y-6"
      >
        {loadingRefs && (
          <div className="flex items-center gap-2 text-gray-500 text-sm">
            <Loader2 className="animate-spin" size={18} />
            جاري تحميل القوائم المرجعية...
          </div>
        )}

        {step === 0 && (
          <div className="space-y-4 animate-fade-in">
            <label className="block">
              <span className="text-sm font-semibold text-gray-700">
                الاسم الكامل للطالب
              </span>
              <input
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                placeholder="مثال: أحمد محمد علي"
                {...register("full_name", {
                  required: "هذا الحقل مطلوب",
                  minLength: { value: 2, message: "الاسم يجب أن يكون حرفين على الأقل" },
                  maxLength: { value: 255, message: "الاسم طويل جداً" },
                })}
              />
              {errors.full_name && (
                <p className="mt-1 text-xs text-red-600">{errors.full_name.message}</p>
              )}
            </label>
          </div>
        )}

        {step === 1 && (
          <div className="space-y-4 animate-fade-in">
            <label className="block">
              <span className="text-sm font-semibold text-gray-700">القسم الأكاديمي</span>
              <select
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm bg-white focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                {...register("department_id", { required: "اختر القسم" })}
              >
                <option value="">— اختر القسم —</option>
                {departments.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.name}
                  </option>
                ))}
              </select>
              {errors.department_id && (
                <p className="mt-1 text-xs text-red-600">{errors.department_id.message}</p>
              )}
            </label>

            <label className="block">
              <span className="text-sm font-semibold text-gray-700">الدفعة</span>
              <select
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm bg-white focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                {...register("batch_id", { required: "اختر الدفعة" })}
              >
                <option value="">— اختر الدفعة —</option>
                {batches.map((b) => (
                  <option key={b.id} value={b.id}>
                    دفعة {b.year}
                  </option>
                ))}
              </select>
              {errors.batch_id && (
                <p className="mt-1 text-xs text-red-600">{errors.batch_id.message}</p>
              )}
            </label>

            <label className="block">
              <span className="text-sm font-semibold text-gray-700">المرحلة الدراسية الحالية</span>
              <select
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm bg-white focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                {...register("current_stage", {
                  required: true,
                  valueAsNumber: true,
                  min: { value: 1, message: "قيمة غير صالحة" },
                  max: { value: maxStage, message: `لا تتجاوز المرحلة ${maxStage}` },
                })}
              >
                {Array.from({ length: maxStage }, (_, i) => i + 1).map((n) => (
                  <option key={n} value={n}>
                    المرحلة {n}
                  </option>
                ))}
              </select>
              {errors.current_stage && (
                <p className="mt-1 text-xs text-red-600">{errors.current_stage.message}</p>
              )}
            </label>
          </div>
        )}

        {step === 2 && (
          <div className="space-y-4 animate-fade-in">
            <label className="block">
              <span className="text-sm font-semibold text-gray-700">السنة الأكاديمية</span>
              <input
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                placeholder="2025-2026"
                {...register("academic_year", {
                  required: "هذا الحقل مطلوب",
                  pattern: {
                    value: /^\d{4}-\d{4}$/,
                    message: "استخدم الصيغة مثل 2025-2026",
                  },
                })}
              />
              {errors.academic_year && (
                <p className="mt-1 text-xs text-red-600">{errors.academic_year.message}</p>
              )}
            </label>

            <label className="block">
              <span className="text-sm font-semibold text-gray-700 flex items-center gap-2">
                إجمالي الأقساط الدراسية (دينار)
                {previewLoading && (
                  <Loader2 className="animate-spin text-gray-400" size={16} />
                )}
              </span>
              <input
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                placeholder="1500000.00"
                dir="ltr"
                {...register("tuition_amount", {
                  required: "أدخل المبلغ",
                  pattern: {
                    value: /^\d+(\.\d{1,2})?$/,
                    message: "صيغة رقمية صحيحة مطلوبة (مثال: 1500000.00)",
                  },
                })}
              />
              <p className="mt-1 text-xs text-gray-500">
                يُستحسن مطابقة المبلغ لجدول الأقساط المعتمد للقسم والمرحلة.
              </p>
              {errors.tuition_amount && (
                <p className="mt-1 text-xs text-red-600">{errors.tuition_amount.message}</p>
              )}
            </label>

            <label className="block">
              <span className="text-sm font-semibold text-gray-700">خصم ابتدائي (اختياري)</span>
              <select
                className="mt-1.5 w-full rounded-lg border border-gray-300 px-4 py-2.5 text-sm bg-white focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500"
                {...register("discount_id")}
              >
                <option value="">بدون خصم</option>
                {discounts.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.name}{" "}
                    {d.discount_type === "percentage"
                      ? `(${d.value}٪)`
                      : `(${d.value} د.ع.)`}
                  </option>
                ))}
              </select>
            </label>

            <div className="rounded-lg bg-gray-50 border border-gray-100 p-4 text-sm text-gray-600 space-y-1">
              <p className="font-semibold text-navy-900">ملخص الطلب</p>
              <p>الاسم: {watch("full_name") || "—"}</p>
              <p>
                القسم: {selectedDept?.name ?? "—"} — الدفعة:{" "}
                {batches.find((b) => b.id === watch("batch_id"))?.year ?? "—"} — المرحلة:{" "}
                {watch("current_stage")}
              </p>
            </div>
          </div>
        )}

        <div className="flex flex-col-reverse sm:flex-row sm:justify-between gap-3 pt-2">
          <Button
            type="button"
            variant="secondary"
            onClick={goBack}
            disabled={step === 0 || submitting}
            className="gap-2"
          >
            <ChevronRight size={18} />
            السابق
          </Button>

          {step < 2 ? (
            <Button type="button" onClick={() => void goNext()} className="gap-2">
              التالي
              <ChevronLeft size={18} />
            </Button>
          ) : (
            <Button type="submit" disabled={submitting} className="gap-2">
              {submitting ? (
                <Loader2 className="animate-spin" size={18} />
              ) : (
                <CheckCircle2 size={18} />
              )}
              اعتماد التسجيل
            </Button>
          )}
        </div>
      </form>
    </div>
  );
}
