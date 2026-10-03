import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Skeleton } from "@/components/ui/skeleton";
import { errorMessage } from "@/lib/api";
import type { Pair } from "@/lib/envfile";
import { type FileRef, q } from "@/lib/queries";
import type { ImportMode } from "../import/ImportDialog";
import { DeleteKeyDialog } from "./DeleteKeyDialog";
import { FileHeader } from "./FileHeader";
import { type Editing, KeyEditDialog } from "./KeyEditDialog";
import { KeyHistoryDialog } from "./KeyHistoryDialog";
import { SecretsTable } from "./SecretsTable";
import { useFileMutations } from "./useFileMutations";

/** One env file: its secrets and every action on them. */
export function FilePanel({ file, canEdit }: { file: FileRef; canEdit: boolean }) {
  const secrets = useQuery(q.secrets(file));
  const { commit, replace, revert } = useFileMutations(file);
  const [editing, setEditing] = useState<Editing | null>(null);
  const [deleting, setDeleting] = useState<string | null>(null);
  const [historyKey, setHistoryKey] = useState<string | null>(null);

  const rows = useMemo(() => secrets.data?.secrets ?? [], [secrets.data]);
  const pairs = useMemo(() => rows.map((s) => ({ key: s.key, value: s.value })), [rows]);
  const base = secrets.data?.head_commit_id ?? null;

  const importPairs = (next: Pair[], mode: ImportMode) =>
    mode === "replace"
      ? replace.mutateAsync({ base_commit_id: base, secrets: next, message: "Import (replace)" })
      : commit.mutateAsync({ base_commit_id: base, message: "Import (merge)", changes: next.map((p) => ({ key: p.key, op: "set" as const, value: p.value })) });

  return (
    <div className="space-y-4">
      <FileHeader
        file={file}
        pairs={pairs}
        canEdit={canEdit}
        importing={commit.isPending || replace.isPending}
        onImport={importPairs}
        onRevert={(id) => revert.mutateAsync(id)}
        reverting={revert.isPending}
        onAdd={() => setEditing({ mode: "add" })}
      />
      {secrets.isPending ? (
        <Skeleton className="h-32 rounded-xl" />
      ) : secrets.isError ? (
        <p className="rounded-xl border bg-background p-6 text-sm text-destructive">{errorMessage(secrets.error)}</p>
      ) : (
        <SecretsTable
          rows={rows}
          canEdit={canEdit}
          onEdit={(s) => setEditing({ mode: "edit", key: s.key, value: s.value })}
          onHistory={setHistoryKey}
          onDelete={setDeleting}
        />
      )}
      <KeyEditDialog
        editing={editing}
        existingKeys={new Set(rows.map((s) => s.key))}
        pending={commit.isPending}
        onClose={() => setEditing(null)}
        onSave={(key, value, message) => commit.mutateAsync({ base_commit_id: base, message: message || undefined, changes: [{ key, op: "set", value }] })}
      />
      <DeleteKeyDialog
        secretKey={deleting}
        onClose={() => setDeleting(null)}
        onConfirm={(key) => commit.mutate({ base_commit_id: base, changes: [{ key, op: "delete" }] })}
      />
      <KeyHistoryDialog file={file} secretKey={historyKey} onClose={() => setHistoryKey(null)} />
    </div>
  );
}
