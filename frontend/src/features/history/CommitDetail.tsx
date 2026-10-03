import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { SecretValue } from "@/components/SecretValue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { S } from "@/lib/api";
import { type FileRef, q } from "@/lib/queries";
import { RevertButton } from "./RevertButton";

type Props = { file: FileRef; commitId: string; canEdit: boolean; reverting: boolean; onRevert: (id: string) => void };

/** One commit's metadata and per-key before/after values. */
export function CommitDetail({ file, commitId, canEdit, reverting, onRevert }: Props) {
  const detail = useQuery(q.commit(file, commitId));
  const [reveal, setReveal] = useState(false);
  const c = detail.data;
  if (!c) return null;
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-start gap-2">
        <div className="min-w-0 flex-1">
          <p className="font-medium">{c.message}</p>
          <p className="text-xs text-muted-foreground">
            {c.author.name} · {new Date(c.created_at).toLocaleString()}
          </p>
          <p className="mt-1 truncate font-mono text-[11px] text-muted-foreground" title={c.hash}>
            {c.hash}
          </p>
        </div>
        <Button size="sm" variant="ghost" onClick={() => setReveal((r) => !r)}>
          {reveal ? "Hide values" : "Reveal values"}
        </Button>
        {canEdit && <RevertButton pending={reverting} onConfirm={() => onRevert(c.id)} />}
      </div>
      <div className="rounded-lg border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Key</TableHead>
              <TableHead>Before</TableHead>
              <TableHead>After</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {c.changes.map((ch) => (
              <ChangeRow key={ch.key} change={ch} reveal={reveal} />
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}

function ChangeRow({ change, reveal }: { change: S["ChangeDetail"]; reveal: boolean }) {
  const badge = change.op === "delete" ? <Badge variant="destructive">deleted</Badge> : change.old_value == null ? <Badge variant="secondary">added</Badge> : null;
  return (
    <TableRow>
      <TableCell className="align-top">
        <div className="flex items-center gap-2">
          <code className="text-xs font-semibold">{change.key}</code>
          {badge}
        </div>
      </TableCell>
      <TableCell className="max-w-56 align-top">
        <SecretValue value={change.old_value} revealAll={reveal} />
      </TableCell>
      <TableCell className="max-w-56 align-top">
        <SecretValue value={change.new_value} revealAll={reveal} />
      </TableCell>
    </TableRow>
  );
}
