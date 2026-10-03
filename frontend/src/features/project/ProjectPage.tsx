import { useQuery } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { ChevronLeft } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { MembersTab } from "@/features/members/MembersTab";
import { SecretsTab } from "@/features/secrets/SecretsTab";
import { errorMessage, roleLabel } from "@/lib/api";
import { q } from "@/lib/queries";

export function ProjectPage() {
  const { slug } = useParams({ strict: false }) as { slug: string };
  const project = useQuery(q.project(slug));
  if (project.isPending) return <Skeleton className="h-40 rounded-xl" />;
  if (project.isError)
    return (
      <div className="space-y-2">
        <BackLink />
        <p className="text-muted-foreground">{errorMessage(project.error)}</p>
      </div>
    );
  const p = project.data;
  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <BackLink />
        <div className="flex flex-wrap items-center gap-3">
          <h1 className="text-2xl font-semibold tracking-tight">{p.name}</h1>
          <code className="rounded bg-muted px-1.5 py-0.5 text-xs">{p.slug}</code>
          <Badge variant={p.role === "admin" ? "default" : "secondary"}>{roleLabel[p.role]}</Badge>
        </div>
      </div>
      <Tabs defaultValue="secrets">
        <TabsList>
          <TabsTrigger value="secrets">Secrets</TabsTrigger>
          <TabsTrigger value="members">Members</TabsTrigger>
        </TabsList>
        <TabsContent value="secrets" className="pt-4">
          <SecretsTab project={p} />
        </TabsContent>
        <TabsContent value="members" className="pt-4">
          <MembersTab project={p} />
        </TabsContent>
      </Tabs>
    </div>
  );
}

function BackLink() {
  return (
    <Link to="/" className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ChevronLeft className="size-4" /> Projects
    </Link>
  );
}
