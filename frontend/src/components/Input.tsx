// =============================================================================
// ShaabUni — Input Component
// Accessible form input with label, error state, and RTL support.
// =============================================================================

import { type InputHTMLAttributes, forwardRef, useId } from "react";
import { cn } from "@/utils";

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  hint?: string;
  icon?: React.ReactNode;
}

const Input = forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, hint, icon, className, id, ...props }, ref) => {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const errorId = error ? `${inputId}-error` : undefined;

    return (
      <div className="w-full">
        {label && (
          <label
            htmlFor={inputId}
            className="block text-sm font-medium text-gray-700 mb-1.5"
          >
            {label}
          </label>
        )}

        <div className="relative">
          {icon && (
            <span className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 pointer-events-none">
              {icon}
            </span>
          )}

          <input
            ref={ref}
            id={inputId}
            aria-invalid={!!error}
            aria-describedby={errorId}
            className={cn(
              "w-full px-4 py-2.5 text-sm rounded-lg border bg-white transition-all duration-200",
              "placeholder:text-gray-400",
              "focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500",
              error
                ? "border-red-400 focus:ring-red-500/30 focus:border-red-500"
                : "border-gray-300 hover:border-gray-400",
              icon ? "pr-10" : undefined,
              "disabled:bg-gray-50 disabled:text-gray-500 disabled:cursor-not-allowed",
              className
            )}
            {...props}
          />
        </div>

        {error && (
          <p id={errorId} className="mt-1.5 text-xs text-red-600 font-medium" role="alert">
            {error}
          </p>
        )}

        {hint && !error && (
          <p className="mt-1.5 text-xs text-gray-500">{hint}</p>
        )}
      </div>
    );
  }
);

Input.displayName = "Input";
export default Input;
