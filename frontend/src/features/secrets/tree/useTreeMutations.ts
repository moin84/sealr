import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api, call, errorMessage } from "@/lib/api";

export type TreeItem = { folder: string; file?: string };

/** Create and delete folders and files (project admins only). */
export function useTreeMutations(slug: string) {
  const qc = useQueryClient();
  const refresh = () => qc.invalidateQueries({ queryKey: ["project", slug, "folders"] });

  const createFolder = useMutation({
    mutationFn: (name: string) => call(api.POST("/api/v1/projects/{slug}/folders", { params: { path: { slug } }, body: { name } })),
    onSuccess: refresh,
  });
  const createFile = useMutation({
    mutationFn: ({ folder, name }: { folder: string; name: string }) =>
      call(api.POST("/api/v1/projects/{slug}/folders/{folder}/files", { params: { path: { slug, folder } }, body: { name } })),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: ({ folder, file }: TreeItem) =>
      file
        ? call(api.DELETE("/api/v1/projects/{slug}/folders/{folder}/files/{file}", { params: { path: { slug, folder, file } } }))
        : call(api.DELETE("/api/v1/projects/{slug}/folders/{folder}", { params: { path: { slug, folder } } })),
    onSuccess: () => {
      toast.success("Deleted");
      void refresh();
    },
    onError: (e) => toast.error(errorMessage(e)),
  });
  return { createFolder, createFile, remove };
}
