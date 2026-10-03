import { useEffect, useState } from "react";
import { Copy, Eye, EyeOff } from "lucide-react";
import { Button } from "@/components/ui/button";
import { copy } from "@/lib/clipboard";
import { cn } from "@/lib/utils";

/** A secret value, masked until revealed. */
export function SecretValue({ value, revealAll, className }: { value: string | null | undefined; revealAll?: boolean; className?: string }) {
  const [shown, setShown] = useState(false);
  useEffect(() => setShown(!!revealAll), [revealAll]);
  if (value == null) return <span className="text-muted-foreground">—</span>;
  return (
    <div className={cn("group flex min-w-0 items-center gap-1", className)}>
      <code
        className={cn(
          "min-w-0 flex-1 rounded px-1.5 py-0.5 font-mono text-xs break-all",
          shown ? "bg-muted whitespace-pre-wrap" : "select-none tracking-widest text-muted-foreground",
        )}
      >
        {shown ? value || <span className="italic text-muted-foreground">(empty)</span> : "•".repeat(Math.min(Math.max(value.length, 8), 24))}
      </code>
      <Button variant="ghost" size="icon-xs" onClick={() => setShown((s) => !s)} aria-label={shown ? "Hide" : "Reveal"}>
        {shown ? <EyeOff /> : <Eye />}
      </Button>
      <Button variant="ghost" size="icon-xs" onClick={() => copy(value, "Value copied")} aria-label="Copy value">
        <Copy />
      </Button>
    </div>
  );
}
