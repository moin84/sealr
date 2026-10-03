import { Check } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import type { S } from "@/lib/api";
import { CopyField } from "./CopyField";

/** Shows a new invitation's one-time code and link. */
export function InviteCreated({ created, onDone }: { created: S["CreatedInvitation"]; onDone: () => void }) {
  const link = `${window.location.origin}/invite#code=${encodeURIComponent(created.code)}`;
  const expires = new Date(created.invitation.expires_at).toLocaleDateString();
  return (
    <>
      <DialogHeader>
        <DialogTitle className="flex items-center gap-2">
          <Check className="size-5 text-green-600" /> Invitation created
        </DialogTitle>
        <DialogDescription>
          Send this to {created.invitation.email}. The code is shown only once and expires on {expires}.
        </DialogDescription>
      </DialogHeader>
      <div className="grid gap-3">
        <CopyField label="Invitation code" value={created.code} />
        <CopyField label="Invitation link" value={link} />
        <p className="text-xs text-muted-foreground">
          From the CLI they can run <code className="rounded bg-muted px-1">sealr signup</code> and paste the code.
        </p>
      </div>
      <DialogFooter>
        <Button onClick={onDone}>Done</Button>
      </DialogFooter>
    </>
  );
}
