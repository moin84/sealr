import { useMemo, useState } from "react";
import { type SortingState, flexRender, getCoreRowModel, getFilteredRowModel, getSortedRowModel, useReactTable } from "@tanstack/react-table";
import { Eye, EyeOff, KeyRound, Search } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { S } from "@/lib/api";
import type { RowHandlers } from "./SecretRowActions";
import { secretColumns } from "./secretColumns";

type Props = RowHandlers & { rows: S["Secret"][]; canEdit: boolean };

/** Filterable, sortable table of secrets; values stay masked until revealed. */
export function SecretsTable({ rows, canEdit, ...handlers }: Props) {
  const [revealAll, setRevealAll] = useState(false);
  const [filter, setFilter] = useState("");
  const [sorting, setSorting] = useState<SortingState>([]);
  const columns = useMemo(
    () => secretColumns({ revealAll, canEdit, ...handlers }),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- handlers are stable setters
    [revealAll, canEdit],
  );
  const table = useReactTable({
    data: rows,
    columns,
    state: { globalFilter: filter, sorting },
    onGlobalFilterChange: setFilter,
    onSortingChange: setSorting,
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    getSortedRowModel: getSortedRowModel(),
  });

  if (rows.length === 0) return <EmptyState canEdit={canEdit} />;
  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2">
        <div className="relative max-w-xs flex-1">
          <Search className="absolute left-2.5 top-2 size-4 text-muted-foreground" />
          <Input placeholder="Filter keys" className="pl-8" value={filter} onChange={(e) => setFilter(e.target.value)} />
        </div>
        <Button variant="ghost" size="sm" onClick={() => setRevealAll((r) => !r)}>
          {revealAll ? <EyeOff /> : <Eye />} {revealAll ? "Hide all" : "Reveal all"}
        </Button>
      </div>
      <div className="rounded-xl border bg-background">
        <Table className="table-fixed">
          <colgroup>
            <col className="w-[30%]" />
            <col />
            <col className="w-44" />
            <col className="w-12" />
          </colgroup>
          <TableHeader>
            {table.getHeaderGroups().map((hg) => (
              <TableRow key={hg.id}>
                {hg.headers.map((h) => (
                  <TableHead key={h.id}>{h.isPlaceholder ? null : flexRender(h.column.columnDef.header, h.getContext())}</TableHead>
                ))}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {table.getRowModel().rows.map((row) => (
              <TableRow key={row.id}>
                {row.getVisibleCells().map((cell) => (
                  <TableCell key={cell.id} className="truncate align-top">
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}

function EmptyState({ canEdit }: { canEdit: boolean }) {
  return (
    <div className="flex flex-col items-center gap-2 rounded-xl border bg-background py-14 text-center">
      <KeyRound className="size-8 text-muted-foreground" />
      <p className="font-medium">No variables yet</p>
      <p className="text-sm text-muted-foreground">
        {canEdit ? "Add keys one by one, import a .env file, or paste one." : "Nothing has been added to this file yet."}
      </p>
    </div>
  );
}
