import { useQuery } from "@tanstack/react-query";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import type { Role } from "@/lib/api";
import { q } from "@/lib/queries";
import { RoleSelect } from "./RoleSelect";

export type Grants = Record<string, Role>;

type Props = { grants: Grants; onChange: (g: Grants) => void };

/** Pick any number of projects, each with its own role. */
export function ProjectGrantPicker({ grants, onChange }: Props) {
  const projects = useQuery(q.projects());
  const toggle = (slug: string, on: boolean) => {
    const next = { ...grants };
    if (on) next[slug] = "admin";
    else delete next[slug];
    onChange(next);
  };
  return (
    <div className="grid gap-2">
      <Label>Projects (optional)</Label>
      <div className="max-h-64 space-y-1 overflow-y-auto rounded-lg border p-2">
        {projects.data?.length === 0 && <p className="p-2 text-sm text-muted-foreground">No projects yet.</p>}
        {projects.data?.map((p) => (
          <div key={p.slug} className="flex items-center gap-3 rounded-md px-2 py-1.5 hover:bg-muted/50">
            <Checkbox id={`grant-${p.slug}`} checked={p.slug in grants} onCheckedChange={(c) => toggle(p.slug, !!c)} />
            <Label htmlFor={`grant-${p.slug}`} className="flex-1 font-normal">
              {p.name}
            </Label>
            {p.slug in grants && <RoleSelect value={grants[p.slug]} onChange={(r) => onChange({ ...grants, [p.slug]: r })} />}
          </div>
        ))}
      </div>
      <p className="text-xs text-muted-foreground">Project admins can manage that project's members.</p>
    </div>
  );
}
