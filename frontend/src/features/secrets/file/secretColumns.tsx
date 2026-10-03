import type { ColumnDef } from "@tanstack/react-table";
import { ArrowUpDown } from "lucide-react";
import { SecretValue } from "@/components/SecretValue";
import type { S } from "@/lib/api";
import { ago } from "@/lib/time";
import { type RowHandlers, SecretRowActions } from "./SecretRowActions";

type Options = RowHandlers & { revealAll: boolean; canEdit: boolean };

/** Column definitions for the secrets table. */
export function secretColumns({ revealAll, canEdit, ...handlers }: Options): ColumnDef<S["Secret"]>[] {
  return [
    {
      accessorKey: "key",
      header: ({ column }) => (
        <button className="flex items-center gap-1" onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}>
          Key <ArrowUpDown className="size-3" />
        </button>
      ),
      cell: ({ row }) => <code className="text-xs font-semibold">{row.original.key}</code>,
    },
    {
      accessorKey: "value",
      header: "Value",
      enableGlobalFilter: false, // never search inside secret values
      cell: ({ row }) => <SecretValue value={row.original.value} revealAll={revealAll} />,
    },
    {
      id: "updated",
      header: "Last changed",
      cell: ({ row }) => (
        <span className="whitespace-nowrap text-xs text-muted-foreground" title={new Date(row.original.updated_at).toLocaleString()}>
          {row.original.updated_by.name} · {ago(row.original.updated_at)}
        </span>
      ),
    },
    {
      id: "actions",
      cell: ({ row }) => <SecretRowActions secret={row.original} canEdit={canEdit} {...handlers} />,
    },
  ];
}
