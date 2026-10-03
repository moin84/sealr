import { useQuery } from "@tanstack/react-query";
import { InviteDialog } from "@/features/invitations/InviteDialog";
import type { S } from "@/lib/api";
import { q } from "@/lib/queries";
import { AddExistingUserDialog } from "./AddExistingUserDialog";
import { MembersTable } from "./MembersTable";

export function MembersTab({ project }: { project: S["Project"] }) {
  const members = useQuery(q.members(project.slug));
  const isAdmin = project.role === "admin";
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-2">
        <p className="text-sm text-muted-foreground">Roles apply to this project's secrets. The super admin always has full access.</p>
        {isAdmin && (
          <div className="ml-auto flex gap-2">
            <AddExistingUserDialog project={project} memberIds={new Set(members.data?.map((m) => m.user.id))} />
            <InviteDialog project={project} />
          </div>
        )}
      </div>
      <MembersTable slug={project.slug} members={members.data ?? []} canManage={isAdmin} />
    </div>
  );
}
