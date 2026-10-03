import { useMemo, useState } from "react";
import { FileUp } from "lucide-react";
import { FormError } from "@/components/form/FormError";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { type Pair, diffEnv, parseEnv } from "@/lib/envfile";
import { ImportPreview } from "./ImportPreview";
import { ImportSource } from "./ImportSource";

export type ImportMode = "merge" | "replace";

type Props = {
  current: Pair[];
  pending: boolean;
  onApply: (pairs: Pair[], mode: ImportMode) => Promise<unknown>;
};

function parse(text: string): { pairs: Pair[]; error: string | null } {
  if (!text.trim()) return { pairs: [], error: null };
  try {
    return { pairs: parseEnv(text), error: null };
  } catch (e) {
    return { pairs: [], error: (e as Error).message };
  }
}

/** Bring in many keys at once; shows what will change before saving. */
export function ImportDialog({ current, pending, onApply }: Props) {
  const [open, setOpen] = useState(false);
  const [text, setText] = useState("");
  const [mode, setMode] = useState<ImportMode>("merge");
  const parsed = useMemo(() => parse(text), [text]);
  const diff = useMemo(() => {
    const d = diffEnv(current, parsed.pairs);
    return mode === "merge" ? { ...d, removed: [] } : d;
  }, [current, parsed.pairs, mode]);
  const changes = diff.added.length + diff.updated.length + diff.removed.length;

  const onOpenChange = (o: boolean) => {
    setOpen(o);
    if (o) return;
    setText("");
    setMode("merge");
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button variant="outline">
          <FileUp /> Import .env
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Import variables</DialogTitle>
          <DialogDescription>Paste the contents of a .env file or choose one. Nothing is saved until you confirm.</DialogDescription>
        </DialogHeader>
        <ImportSource text={text} onChange={setText} />
        <FormError message={parsed.error} />
        {parsed.pairs.length > 0 && <ImportPreview mode={mode} onModeChange={setMode} diff={diff} />}
        <DialogFooter>
          <Button
            disabled={!parsed.pairs.length || changes === 0 || pending}
            variant={diff.removed.length ? "destructive" : "default"}
            onClick={() => onApply(parsed.pairs, mode).then(() => onOpenChange(false), () => {})}
          >
            Apply {changes > 0 && `(+${diff.added.length} ~${diff.updated.length} -${diff.removed.length})`}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
