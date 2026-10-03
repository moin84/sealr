import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Mail, X } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { api, call, errorMessage, roleLabel } from "@/lib/api";
import { q } from "@/lib/queries";

/** Invitations not yet accepted, with a revoke action. */
export function PendingInvitations() {
  const invites = useQuery(q.invitations());
  const qc = useQueryClient();
  const revoke = useMutation({
    mutationFn: (invitationId: string) => call(api.DELETE("/api/v1/invitations/{invitationId}", { params: { path: { invitationId } } })),
    onSuccess: () => {
      toast.success("Invitation revoked");
      void qc.invalidateQueries({ queryKey: ["invitations"] });
    },
    onError: (e) => toast.error(errorMessage(e)),
  });
  if (!invites.data?.length) return null;
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <Mail className="size-4" /> Pending invitations
        </CardTitle>
      </CardHeader>
      <CardContent className="divide-y">
        {invites.data.map((i) => (
          <div key={i.id} className="flex flex-wrap items-center gap-3 py-2.5 text-sm">
            <span className="font-medium">{i.email}</span>
            <span className="flex flex-wrap gap-1">
              {i.grants.map((g) => (
                <Badge key={g.project_slug} variant="outline">
                  {g.project_name} · {roleLabel[g.role]}
                </Badge>
              ))}
            </span>
            <span className="ml-auto text-xs text-muted-foreground">
              by {i.invited_by.name} · expires {new Date(i.expires_at).toLocaleDateString()}
            </span>
            <Button variant="ghost" size="icon-sm" onClick={() => revoke.mutate(i.id)} aria-label={`Revoke invitation for ${i.email}`}>
              <X />
            </Button>
          </div>
        ))}
      </CardContent>
    </Card>
  );
}
