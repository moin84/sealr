import { useMutation } from "@tanstack/react-query";
import { ShieldAlert, ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";
import { api, call, errorMessage } from "@/lib/api";
import type { FileRef } from "@/lib/queries";

/** Recomputes the file's hash chain on the server and shows the result. */
export function VerifyIntegrity({ file }: { file: FileRef }) {
  const verify = useMutation({
    mutationFn: () =>
      call(api.GET("/api/v1/projects/{slug}/folders/{folder}/files/{file}/verify", { params: { path: { slug: file.slug, folder: file.folder, file: file.file } } })),
  });
  const result = verify.data;
  return (
    <span className="flex items-center gap-2 text-sm font-normal">
      {result?.valid && (
        <span className="flex items-center gap-1 text-green-600">
          <ShieldCheck className="size-4" /> {result.commits_checked} commits verified
        </span>
      )}
      {result && !result.valid && (
        <span className="flex items-center gap-1 text-destructive">
          <ShieldAlert className="size-4" /> Tampering detected
        </span>
      )}
      {verify.error && <span className="text-destructive">{errorMessage(verify.error)}</span>}
      <Button size="sm" variant="ghost" onClick={() => verify.mutate()} disabled={verify.isPending}>
        <ShieldCheck /> Verify integrity
      </Button>
    </span>
  );
}
