import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { UserPlus } from "lucide-react";
import { FormError } from "@/components/form/FormError";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { type S, api, call, errorMessage } from "@/lib/api";
import { InviteCreated } from "./InviteCreated";
import { type Grants, ProjectGrantPicker } from "./ProjectGrantPicker";
import { RoleSelect } from "./RoleSelect";

/**
 * Invite someone by email. Without `project`, the super admin can grant
 * roles on several projects at once; with it, the invite is for that
 * project only and asks for the role.
 */
export function InviteDialog({ project }: { project?: S["Project"] }) {
  const initialGrants = (): Grants => (project ? { [project.slug]: "viewer" } : {});
  const [open, setOpen] = useState(false);
  const [email, setEmail] = useState("");
  const [grants, setGrants] = useState<Grants>(initialGrants);
  const qc = useQueryClient();
  const create = useMutation({
    mutationFn: () =>
      call(api.POST("/api/v1/invitations", {
        body: { email, grants: Object.entries(grants).map(([project_slug, role]) => ({ project_slug, role })) },
      })),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["invitations"] }),
  });

  const onOpenChange = (o: boolean) => {
    setOpen(o);
    if (o) return;
    setEmail("");
    setGrants(initialGrants());
    create.reset();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button variant={project ? "outline" : "default"}>
          <UserPlus /> {project ? "Invite member" : "Add members"}
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-lg">
        {create.data ? (
          <InviteCreated created={create.data} onDone={() => onOpenChange(false)} />
        ) : (
          <form
            className="grid gap-4"
            onSubmit={(e) => {
              e.preventDefault();
              create.mutate();
            }}
          >
            <DialogHeader>
              <DialogTitle>{project ? `Invite to ${project.name}` : "Add a member"}</DialogTitle>
              <DialogDescription>They'll get a one-time code to create their account.</DialogDescription>
            </DialogHeader>
            <div className="grid gap-1.5">
              <Label htmlFor="invite-email">Email</Label>
              <Input id="invite-email" type="email" required autoFocus value={email} onChange={(e) => setEmail(e.target.value)} />
            </div>
            {project ? (
              <div className="grid gap-1.5">
                <Label htmlFor="invite-role">Role</Label>
                <RoleSelect id="invite-role" value={grants[project.slug]} onChange={(r) => setGrants({ [project.slug]: r })} />
              </div>
            ) : (
              <ProjectGrantPicker grants={grants} onChange={setGrants} />
            )}
            <FormError message={create.error ? errorMessage(create.error) : null} />
            <DialogFooter>
              <Button type="submit" disabled={!email || create.isPending}>
                Create invitation
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
