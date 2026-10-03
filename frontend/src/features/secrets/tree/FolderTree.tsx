import { useState } from "react";
import { FolderPlus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { type S, errorMessage } from "@/lib/api";
import type { Selection } from "../useFileSelection";
import { DeleteTreeItemDialog } from "./DeleteTreeItemDialog";
import { FolderItem } from "./FolderItem";
import { NameDialog } from "./NameDialog";
import { type TreeItem, useTreeMutations } from "./useTreeMutations";

type Props = {
  slug: string;
  folders: S["Folder"][];
  isAdmin: boolean;
  selected: Selection;
  onSelect: (s: Selection) => void;
};

/** Sidebar of environment folders and files; admins can create and delete. */
export function FolderTree({ slug, folders, isAdmin, selected, onSelect }: Props) {
  const { createFolder, createFile, remove } = useTreeMutations(slug);
  const [creating, setCreating] = useState<{ folder?: string } | null>(null);
  const [deleting, setDeleting] = useState<TreeItem | null>(null);
  const inFolder = creating?.folder;
  const pending = createFolder.isPending || createFile.isPending;
  const error = createFolder.error ?? createFile.error;

  const closeCreate = () => {
    setCreating(null);
    createFolder.reset();
    createFile.reset();
  };
  const submitCreate = async (name: string) => {
    if (inFolder) {
      await createFile.mutateAsync({ folder: inFolder, name });
      onSelect({ folder: inFolder, file: name });
    } else {
      await createFolder.mutateAsync(name);
    }
    closeCreate();
  };

  return (
    <aside className="space-y-2">
      <div className="flex items-center justify-between">
        <h3 className="text-xs font-medium uppercase tracking-wide text-muted-foreground">Environments</h3>
        {isAdmin && (
          <Button size="icon-sm" variant="ghost" onClick={() => setCreating({})} aria-label="New folder">
            <FolderPlus />
          </Button>
        )}
      </div>
      {folders.length === 0 && (
        <p className="rounded-lg border border-dashed p-3 text-xs text-muted-foreground">
          {isAdmin ? "Create a folder such as prod, staging or dev." : "No environments yet."}
        </p>
      )}
      {folders.map((f) => (
        <FolderItem key={f.id} folder={f} isAdmin={isAdmin} selected={selected} onSelect={onSelect} onNewFile={(folder) => setCreating({ folder })} onDelete={setDeleting} />
      ))}
      <NameDialog
        open={!!creating}
        title={inFolder ? `New file in ${inFolder}` : "New environment folder"}
        description={inFolder ? "Files hold variables, e.g. .env.backend or .env.frontend." : "Folders are environments, e.g. prod, staging, dev."}
        placeholder={inFolder ? ".env.backend" : "prod"}
        error={error ? errorMessage(error) : null}
        pending={pending}
        onClose={closeCreate}
        onSubmit={(name) => void submitCreate(name).catch(() => {})}
      />
      <DeleteTreeItemDialog item={deleting} onClose={() => setDeleting(null)} onConfirm={(item) => remove.mutate(item)} />
    </aside>
  );
}
