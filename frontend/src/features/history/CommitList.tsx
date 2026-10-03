import type { S } from "@/lib/api";
import { ago } from "@/lib/time";
import { cn } from "@/lib/utils";

type Props = { commits?: S["CommitSummary"][]; selected: string | null; onSelect: (id: string) => void };

export function CommitList({ commits, selected, onSelect }: Props) {
  return (
    <div className="overflow-y-auto rounded-lg border">
      {commits?.length === 0 && <p className="p-4 text-sm text-muted-foreground">No changes yet.</p>}
      {commits?.map((c) => (
        <button
          key={c.id}
          onClick={() => onSelect(c.id)}
          className={cn("block w-full border-b px-3 py-2.5 text-left last:border-b-0 hover:bg-muted/50", selected === c.id && "bg-muted")}
        >
          <div className="flex items-center gap-2">
            <code className="text-xs text-amber-600">{c.hash.slice(0, 10)}</code>
            <span className="truncate text-sm font-medium">{c.message}</span>
          </div>
          <div className="mt-0.5 text-xs text-muted-foreground">
            {c.author.name} · {ago(c.created_at)}
          </div>
        </button>
      ))}
    </div>
  );
}
