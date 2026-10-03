import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { UserPlus } from "lucide-react";
import { toast } from "sonner";
import { FormError } from "@/components/form/FormError";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { RoleSelect } from "@/features/invitations/RoleSelect";
import { type Role, type S, api, call, errorMessage } from "@/lib/api";
import { q } from "@/lib/queries";

type Props = { project: S["Project"]; memberIds: Set<string> };

/** Give someone who already has an account access to this project. */
export function AddExistingUserDialog({ project, memberIds }: Props) {
  const [open, setOpen] = useState(false);
  const [userId, setUserId] = useState("");
  const [role, setRole] = useState<Role>("viewer");
  const users = useQuery({ ...q.users(), enabled: open });
  const qc = useQueryClient();
  const add = useMutation({
    mutationFn: () => call(api.POST("/api/v1/projects/{slug}/members", { params: { path: { slug: project.slug } }, body: { user_id: userId, role } })),
    onSuccess: () => {
      toast.success("Member added");
      void qc.invalidateQueries({ queryKey: ["project", project.slug, "members"] });
      setOpen(false);
    },
  });
  const candidates = users.data?.filter((u) => !u.is_super_admin && !memberIds.has(u.id)) ?? [];
  const onOpenChange = (o: boolean) => {
    setOpen(o);
    setUserId("");
    setRole("viewer");
    add.reset();
  };
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogTrigger asChild>
        <Button variant="outline">
          <UserPlus /> Add existing user
        </Button>
      </DialogTrigger>
      <DialogContent>
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            add.mutate();
          }}
        >
          <DialogHeader>
            <DialogTitle>Add to {project.name}</DialogTitle>
            <DialogDescription>Give someone who already has an account access to this project.</DialogDescription>
          </DialogHeader>
          <div className="grid gap-1.5">
            <Label>User</Label>
            <Select value={userId} onValueChange={setUserId}>
              <SelectTrigger>
                <SelectValue placeholder={candidates.length ? "Choose a user" : "Everyone is already a member"} />
              </SelectTrigger>
              <SelectContent>
                {candidates.map((u) => (
                  <SelectItem key={u.id} value={u.id}>
                    {u.name} <span className="text-muted-foreground">({u.email})</span>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          <div className="grid gap-1.5">
            <Label>Role</Label>
            <RoleSelect value={role} onChange={setRole} />
          </div>
          <FormError message={add.error ? errorMessage(add.error) : null} />
          <DialogFooter>
            <Button type="submit" disabled={!userId || add.isPending}>
              Add
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
