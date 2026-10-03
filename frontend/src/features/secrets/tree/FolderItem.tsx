import { FileText, Folder, MoreHorizontal, Plus, Trash2 } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import type { S } from "@/lib/api";
import { cn } from "@/lib/utils";
import type { Selection } from "../useFileSelection";
import type { TreeItem } from "./useTreeMutations";

type Props = {
  folder: S["Folder"];
  isAdmin: boolean;
  selected: Selection;
  onSelect: (s: Selection) => void;
  onNewFile: (folder: string) => void;
  onDelete: (item: TreeItem) => void;
};

/** One environment folder and its files. */
export function FolderItem({ folder, isAdmin, selected, onSelect, onNewFile, onDelete }: Props) {
  return (
    <div>
      <div className="flex items-center gap-1.5 px-1 py-1 text-sm font-medium">
        <Folder className="size-4 text-amber-500" />
        <span className="flex-1 truncate">{folder.name}</span>
        {isAdmin && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button size="icon-xs" variant="ghost" aria-label={`${folder.name} actions`}>
                <MoreHorizontal />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={() => onNewFile(folder.name)}>
                <Plus /> New file
              </DropdownMenuItem>
              <DropdownMenuItem variant="destructive" onClick={() => onDelete({ folder: folder.name })}>
                <Trash2 /> Delete folder
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
      <div className="ml-3 border-l pl-2">
        {folder.files.map((file) => {
          const active = selected?.folder === folder.name && selected.file === file.name;
          return (
            <div
              key={file.id}
              className={cn(
                "group flex items-center gap-1.5 rounded-md px-2 py-1 text-sm",
                active ? "bg-indigo-500/10 text-indigo-700 dark:text-indigo-300" : "hover:bg-muted",
              )}
            >
              <button className="flex min-w-0 flex-1 items-center gap-1.5 text-left" onClick={() => onSelect({ folder: folder.name, file: file.name })}>
                <FileText className="size-3.5 shrink-0" />
                <span className="truncate font-mono text-xs">{file.name}</span>
                <span className="ml-auto text-[10px] text-muted-foreground">{file.secret_count}</span>
              </button>
              {isAdmin && (
                <Button
                  size="icon-xs"
                  variant="ghost"
                  className="opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
                  onClick={() => onDelete({ folder: folder.name, file: file.name })}
                  aria-label={`Delete ${file.name}`}
                >
                  <Trash2 />
                </Button>
              )}
            </div>
          );
        })}
        {folder.files.length === 0 && isAdmin && (
          <button className="px-2 py-1 text-xs text-muted-foreground hover:text-foreground" onClick={() => onNewFile(folder.name)}>
            + Add a file like .env.backend
          </button>
        )}
      </div>
    </div>
  );
}
