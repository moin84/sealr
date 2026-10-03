import { useQuery } from "@tanstack/react-query";
import type { S } from "@/lib/api";
import { q } from "@/lib/queries";
import { FilePanel } from "./file/FilePanel";
import { FolderTree } from "./tree/FolderTree";
import { useFileSelection } from "./useFileSelection";

/** Environments and files on the left, the selected file's secrets on the right. */
export function SecretsTab({ project }: { project: S["Project"] }) {
  const folders = useQuery(q.folders(project.slug));
  const [selected, select] = useFileSelection(folders.data);
  const isAdmin = project.role === "admin";
  return (
    <div className="grid gap-6 md:grid-cols-[240px_minmax(0,1fr)]">
      <FolderTree slug={project.slug} folders={folders.data ?? []} isAdmin={isAdmin} selected={selected} onSelect={select} />
      <section className="min-w-0">
        {selected ? (
          <FilePanel key={`${selected.folder}/${selected.file}`} file={{ slug: project.slug, ...selected }} canEdit={project.role !== "viewer"} />
        ) : (
          <div className="rounded-xl border border-dashed bg-background p-10 text-center text-sm text-muted-foreground">
            {isAdmin ? "Create a folder and a file to start adding secrets." : "No files to show yet."}
          </div>
        )}
      </section>
    </div>
  );
}
