import { Label } from "@/components/ui/label";
import type { EnvDiff } from "@/lib/envfile";
import { cn } from "@/lib/utils";
import type { ImportMode } from "./ImportDialog";

type Props = { mode: ImportMode; onModeChange: (m: ImportMode) => void; diff: EnvDiff };

/** Merge/replace choice and the resulting +/~/- key list. */
export function ImportPreview({ mode, onModeChange, diff }: Props) {
  const empty = diff.added.length + diff.updated.length + diff.removed.length === 0;
  return (
    <div className="grid gap-3">
      <div className="grid gap-2 sm:grid-cols-2">
        <ModeOption active={mode === "merge"} onClick={() => onModeChange("merge")} title="Merge" body="Add new keys and update changed ones. Keeps keys not in the file." />
        <ModeOption active={mode === "replace"} onClick={() => onModeChange("replace")} title="Replace" body="Make this file exactly match. Keys not in the file are deleted." />
      </div>
      <div className="max-h-40 overflow-y-auto rounded-lg border bg-muted/30 p-3 font-mono text-xs">
        {empty && <p className="text-muted-foreground">No changes: everything already matches.</p>}
        {diff.added.map((k) => (
          <p key={"a" + k} className="text-green-600">+ {k}</p>
        ))}
        {diff.updated.map((k) => (
          <p key={"u" + k} className="text-amber-600">~ {k}</p>
        ))}
        {diff.removed.map((k) => (
          <p key={"r" + k} className="text-red-600">- {k}</p>
        ))}
      </div>
    </div>
  );
}

type OptionProps = { active: boolean; onClick: () => void; title: string; body: string };

function ModeOption({ active, onClick, title, body }: OptionProps) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={active}
      className={cn("rounded-lg border p-3 text-left transition-colors", active ? "border-indigo-500 bg-indigo-500/5" : "hover:bg-muted/40")}
    >
      <Label className="pointer-events-none">{title}</Label>
      <p className="mt-1 text-xs text-muted-foreground">{body}</p>
    </button>
  );
}
