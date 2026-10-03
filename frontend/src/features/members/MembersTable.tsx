import { X } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { RoleSelect } from "@/features/invitations/RoleSelect";
import { type S, roleLabel } from "@/lib/api";
import { useMemberMutations } from "./useMemberMutations";

type Props = { slug: string; members: S["Member"][]; canManage: boolean };

export function MembersTable({ slug, members, canManage }: Props) {
  const { updateRole, remove } = useMemberMutations(slug);
  return (
    <div className="rounded-xl border bg-background">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Name</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Role</TableHead>
            <TableHead className="w-12" />
          </TableRow>
        </TableHeader>
        <TableBody>
          {members.length === 0 && (
            <TableRow>
              <TableCell colSpan={4} className="py-8 text-center text-muted-foreground">
                No members yet. Every project needs at least one admin.
              </TableCell>
            </TableRow>
          )}
          {members.map((m) => (
            <TableRow key={m.user.id}>
              <TableCell className="font-medium">{m.user.name}</TableCell>
              <TableCell className="text-muted-foreground">{m.user.email}</TableCell>
              <TableCell>
                {canManage ? (
                  <RoleSelect value={m.role} onChange={(role) => updateRole.mutate({ userId: m.user.id, role })} />
                ) : (
                  <Badge variant="secondary">{roleLabel[m.role]}</Badge>
                )}
              </TableCell>
              <TableCell>
                {canManage && (
                  <Button variant="ghost" size="icon-sm" aria-label={`Remove ${m.user.name}`} onClick={() => remove.mutate(m.user.id)}>
                    <X />
                  </Button>
                )}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
