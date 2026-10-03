import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { ApiError, type S, api, call, errorMessage } from "@/lib/api";
import type { FileRef } from "@/lib/queries";

/** Write operations on one env file. Each one is a single commit. */
export function useFileMutations(f: FileRef) {
  const qc = useQueryClient();
  const path = { slug: f.slug, folder: f.folder, file: f.file };

  const refresh = () =>
    Promise.all([
      qc.invalidateQueries({ queryKey: ["file", f.slug, f.folder, f.file] }),
      qc.invalidateQueries({ queryKey: ["project", f.slug, "folders"] }),
    ]);

  const onError = (e: unknown) => {
    toast.error(errorMessage(e));
    if (e instanceof ApiError && e.status === 409) void refresh();
  };

  const revert = useMutation({
    mutationFn: (commitId: string) =>
      call(
        api.POST("/api/v1/projects/{slug}/folders/{folder}/files/{file}/commits/{commitId}/revert", {
          params: { path: { ...path, commitId } },
        }),
      ),
    onSuccess: (r) => {
      void refresh();
      if (r.changed) toast.success(r.commit?.message ?? "Reverted");
      else toast("Nothing to revert");
    },
    onError,
  });

  // Success toast with an Undo action that reverts the commit just made.
  const announce = (r: S["CommitResult"]) => {
    void refresh();
    if (!r.changed || !r.commit) {
      toast("No changes");
      return;
    }
    const id = r.commit.id;
    toast.success(r.commit.message, {
      action: { label: "Undo", onClick: () => revert.mutate(id) },
      duration: 10_000,
    });
  };

  const commit = useMutation({
    mutationFn: (body: S["CreateCommitRequest"]) =>
      call(api.POST("/api/v1/projects/{slug}/folders/{folder}/files/{file}/commits", { params: { path }, body })),
    onSuccess: announce,
    onError,
  });

  const replace = useMutation({
    mutationFn: (body: S["ReplaceSecretsRequest"]) =>
      call(api.PUT("/api/v1/projects/{slug}/folders/{folder}/files/{file}/secrets", { params: { path }, body })),
    onSuccess: announce,
    onError,
  });

  return { commit, replace, revert };
}
