import { LockKeyhole } from "lucide-react";

export function Logo() {
  return (
    <span className="flex items-center gap-2 font-semibold tracking-tight">
      <LockKeyhole className="size-5 text-indigo-600 dark:text-indigo-400" />
      Sealr
    </span>
  );
}
