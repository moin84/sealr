import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { History } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { type FileRef, q } from "@/lib/queries";
import { CommitDetail } from "./CommitDetail";
import { CommitList } from "./CommitList";
import { VerifyIntegrity } from "./VerifyIntegrity";

type Props = { file: FileRef; canEdit: boolean; reverting: boolean; onRevert: (commitId: string) => Promise<unknown> };

/** Git-style log of a file: commits, their diffs, revert and verification. */
export function HistoryDialog({ file, canEdit, reverting, onRevert }: Props) {
  const [open, setOpen] = useState(false);
  const [selected, setSelected] = useState<string | null>(null);
  const commits = useQuery({ ...q.commits(file), enabled: open });
  const current = selected ?? commits.data?.[0]?.id ?? null;
  return (
    <Dialog
      open={open}
      onOpenChange={(o) => {
        setOpen(o);
        setSelected(null);
      }}
    >
      <DialogTrigger asChild>
        <Button variant="outline">
          <History /> History
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-5xl">
        <DialogHeader>
          <DialogTitle className="flex flex-wrap items-center gap-3">
            History
            <span className="font-mono text-sm font-normal text-muted-foreground">
              {file.folder}/{file.file}
            </span>
            <span className="ml-auto mr-8">
              <VerifyIntegrity file={file} />
            </span>
          </DialogTitle>
          <DialogDescription>Every change is an append-only, hash-chained commit. Reverting creates a new commit.</DialogDescription>
        </DialogHeader>
        <div className="grid h-[60vh] gap-4 md:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
          <CommitList commits={commits.data} selected={current} onSelect={setSelected} />
          <div className="overflow-y-auto">
            {current && <CommitDetail file={file} commitId={current} canEdit={canEdit} reverting={reverting} onRevert={(id) => void onRevert(id)} />}
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
