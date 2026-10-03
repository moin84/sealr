import { useQuery } from "@tanstack/react-query";
import { InviteDialog } from "@/features/invitations/InviteDialog";
import { PendingInvitations } from "@/features/invitations/PendingInvitations";
import { q } from "@/lib/queries";
import { NewProjectDialog } from "./NewProjectDialog";
import { ProjectGrid } from "./ProjectGrid";

export function DashboardPage() {
  const me = useQuery(q.me());
  const projects = useQuery(q.projects());
  const isSuperAdmin = !!me.data?.user.is_super_admin;
  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Projects</h1>
          <p className="text-sm text-muted-foreground">
            {isSuperAdmin ? "All projects in your organization." : "Projects you are a member of."}
          </p>
        </div>
        {isSuperAdmin && (
          <div className="ml-auto flex gap-2">
            <InviteDialog />
            <NewProjectDialog />
          </div>
        )}
      </div>
      <ProjectGrid projects={projects.data} isSuperAdmin={isSuperAdmin} />
      {me.data?.can_invite && <PendingInvitations />}
    </div>
  );
}
