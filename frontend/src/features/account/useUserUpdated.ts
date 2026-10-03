import { useQueryClient } from "@tanstack/react-query";
import type { S } from "@/lib/api";
import { q } from "@/lib/queries";

/** Puts an updated user into the cache, so the header and lists refresh. */
export function useUserUpdated() {
  const qc = useQueryClient();
  return (user: S["User"]) => {
    qc.setQueryData(q.me().queryKey, (me) => (me ? { ...me, user } : me));
    void qc.invalidateQueries({ queryKey: ["users"] });
    void qc.invalidateQueries({ queryKey: ["project"] });
  };
}
