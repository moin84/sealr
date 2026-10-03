import { useQuery } from "@tanstack/react-query";
import { FolderKey } from "lucide-react";
import { PageHeader } from "@/components/layout/PageHeader";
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
      <PageHeader
        icon={FolderKey}
        title="Projects"
        description={isSuperAdmin ? "All projects in your organization." : "Projects you are a member of."}
        actions={
          isSuperAdmin && (
            <>
              <InviteDialog />
              <NewProjectDialog />
            </>
          )
        }
      />
      <ProjectGrid projects={projects.data} isSuperAdmin={isSuperAdmin} />
      {me.data?.can_invite && <PendingInvitations />}
    </div>
  );
}
