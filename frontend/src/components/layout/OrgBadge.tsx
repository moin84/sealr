import { Building2 } from "lucide-react";

/** The organization name, styled like a button but not clickable. */
export function OrgBadge({ name }: { name: string }) {
  return (
    <span
      title="Organization"
      className="hidden h-8 max-w-56 cursor-default select-none items-center gap-1.5 rounded-md border bg-background px-3 text-sm font-medium shadow-xs sm:inline-flex"
    >
      <Building2 className="size-4 shrink-0 text-indigo-600 dark:text-indigo-400" />
      <span className="truncate">{name}</span>
    </span>
  );
}
