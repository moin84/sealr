import { useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { type Role, api, call, errorMessage } from "@/lib/api";

/** Role changes and removals for one project's members. */
export function useMemberMutations(slug: string) {
  const qc = useQueryClient();
  const done = (msg: string) => () => {
    toast.success(msg);
    void qc.invalidateQueries({ queryKey: ["project", slug, "members"] });
  };
  const onError = (e: unknown) => toast.error(errorMessage(e));

  const updateRole = useMutation({
    mutationFn: ({ userId, role }: { userId: string; role: Role }) =>
      call(api.PUT("/api/v1/projects/{slug}/members/{userId}", { params: { path: { slug, userId } }, body: { role } })),
    onSuccess: done("Role updated"),
    onError,
  });
  const remove = useMutation({
    mutationFn: (userId: string) => call(api.DELETE("/api/v1/projects/{slug}/members/{userId}", { params: { path: { slug, userId } } })),
    onSuccess: done("Member removed"),
    onError,
  });
  return { updateRole, remove };
}
