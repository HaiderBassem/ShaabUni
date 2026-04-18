import { Search } from "lucide-react";
import { cn } from "@/utils";

interface SearchInputProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  className?: string;
  id?: string;
}

export default function SearchInput({
  value,
  onChange,
  placeholder = "بحث...",
  className,
  id,
}: SearchInputProps) {
  return (
    <div className={cn("relative", className)}>
      <span className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 pointer-events-none">
        <Search size={18} />
      </span>
      <input
        id={id}
        type="text"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="w-full pr-10 pl-4 py-2.5 text-sm rounded-lg border border-gray-300 bg-white transition-all duration-200 placeholder:text-gray-400 focus:outline-none focus:ring-2 focus:ring-navy-500/30 focus:border-navy-500 hover:border-gray-400"
      />
    </div>
  );
}
