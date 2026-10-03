import { Link } from "@tanstack/react-router";
import { FolderKey } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { type S, roleLabel } from "@/lib/api";

type Props = { projects?: S["Project"][]; isSuperAdmin: boolean };

export function ProjectGrid({ projects, isSuperAdmin }: Props) {
  if (!projects)
    return (
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {[0, 1, 2].map((i) => (
          <Skeleton key={i} className="h-28 rounded-xl" />
        ))}
      </div>
    );
  if (projects.length === 0)
    return (
      <div className="flex flex-col items-center gap-2 rounded-xl border border-dashed bg-background py-16 text-center">
        <FolderKey className="size-10 text-muted-foreground" />
        <p className="font-medium">No projects yet</p>
        <p className="max-w-sm text-sm text-muted-foreground">
          {isSuperAdmin
            ? "Create your first project, then invite members and assign a project admin."
            : "You haven't been added to any project. Ask an admin to add you."}
        </p>
      </div>
    );
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {projects.map((p) => (
        <Link key={p.slug} to="/projects/$slug" params={{ slug: p.slug }}>
          <Card className="h-full transition-colors hover:border-indigo-400">
            <CardHeader>
              <CardTitle className="flex items-center justify-between gap-2">
                {p.name}
                <Badge variant={p.role === "admin" ? "default" : "secondary"}>{roleLabel[p.role]}</Badge>
              </CardTitle>
              <CardDescription className="font-mono text-xs">{p.slug}</CardDescription>
            </CardHeader>
          </Card>
        </Link>
      ))}
    </div>
  );
}
