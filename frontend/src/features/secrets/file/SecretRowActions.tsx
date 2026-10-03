import { History, MoreHorizontal, Pencil, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import type { S } from "@/lib/api";

export type RowHandlers = {
  onEdit: (s: S["Secret"]) => void;
  onHistory: (key: string) => void;
  onDelete: (key: string) => void;
};

type Props = RowHandlers & { secret: S["Secret"]; canEdit: boolean };

export function SecretRowActions({ secret, canEdit, onEdit, onHistory, onDelete }: Props) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon-sm" aria-label="Actions">
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        {canEdit && (
          <DropdownMenuItem onClick={() => onEdit(secret)}>
            <Pencil /> Edit value
          </DropdownMenuItem>
        )}
        <DropdownMenuItem onClick={() => onHistory(secret.key)}>
          <History /> Key history
        </DropdownMenuItem>
        {canEdit && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem variant="destructive" onClick={() => onDelete(secret.key)}>
              <Trash2 /> Delete
            </DropdownMenuItem>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
