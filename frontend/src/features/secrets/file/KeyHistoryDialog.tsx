import { useQuery } from "@tanstack/react-query";
import { SecretValue } from "@/components/SecretValue";
import { Badge } from "@/components/ui/badge";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { type FileRef, q } from "@/lib/queries";
import { ago } from "@/lib/time";

type Props = { file: FileRef; secretKey: string | null; onClose: () => void };

/** Every change ever made to one key, newest first (blame). */
export function KeyHistoryDialog({ file, secretKey, onClose }: Props) {
  const history = useQuery({ ...q.keyHistory(file, secretKey ?? ""), enabled: !!secretKey });
  return (
    <Dialog open={!!secretKey} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle className="font-mono">{secretKey}</DialogTitle>
          <DialogDescription>Who changed this key and when.</DialogDescription>
        </DialogHeader>
        <div className="max-h-[60vh] space-y-2 overflow-y-auto">
          {history.data?.entries.map((e) => (
            <div key={e.commit_id} className="rounded-lg border p-3">
              <div className="mb-2 flex flex-wrap items-center gap-2 text-sm">
                <Badge variant={e.op === "delete" ? "destructive" : "secondary"}>{e.op === "delete" ? "deleted" : "set"}</Badge>
                <span className="font-medium">{e.author.name}</span>
                <span className="text-muted-foreground" title={new Date(e.created_at).toLocaleString()}>
                  {ago(e.created_at)}
                </span>
                <span className="ml-auto truncate text-xs text-muted-foreground">{e.message}</span>
              </div>
              {e.op === "set" && <SecretValue value={e.value} />}
            </div>
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
}
