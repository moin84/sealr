import { Download, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { HistoryDialog } from "@/features/history/HistoryDialog";
import { download } from "@/lib/clipboard";
import { type Pair, marshalEnv } from "@/lib/envfile";
import type { FileRef } from "@/lib/queries";
import { ImportDialog, type ImportMode } from "../import/ImportDialog";

type Props = {
  file: FileRef;
  pairs: Pair[];
  canEdit: boolean;
  importing: boolean;
  onImport: (pairs: Pair[], mode: ImportMode) => Promise<unknown>;
  onRevert: (commitId: string) => Promise<unknown>;
  reverting: boolean;
  onAdd: () => void;
};

/** File title, CLI hint and the file-level actions. */
export function FileHeader({ file, pairs, canEdit, importing, onImport, onRevert, reverting, onAdd }: Props) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <div>
        <h2 className="font-mono text-lg font-semibold">
          <span className="text-muted-foreground">{file.folder}/</span>
          {file.file}
        </h2>
        <p className="text-xs text-muted-foreground">
          {pairs.length} {pairs.length === 1 ? "key" : "keys"} · CLI:{" "}
          <code>
            sealr get -p {file.slug} -e {file.folder} -n {file.file}
          </code>
        </p>
      </div>
      <div className="ml-auto flex flex-wrap gap-2">
        <HistoryDialog file={file} canEdit={canEdit} onRevert={onRevert} reverting={reverting} />
        <Button variant="outline" onClick={() => download(file.file, marshalEnv(pairs))} disabled={!pairs.length}>
          <Download /> Download
        </Button>
        {canEdit && (
          <>
            <ImportDialog current={pairs} pending={importing} onApply={onImport} />
            <Button onClick={onAdd}>
              <Plus /> Add key
            </Button>
          </>
        )}
      </div>
    </div>
  );
}
