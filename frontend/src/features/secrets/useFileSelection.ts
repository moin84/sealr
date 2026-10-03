import { useEffect, useState } from "react";
import type { S } from "@/lib/api";

export type Selection = { folder: string; file: string } | null;

/** The selected file, kept valid as folders change (defaults to the first file). */
export function useFileSelection(folders: S["Folder"][] | undefined) {
  const [selected, setSelected] = useState<Selection>(null);
  useEffect(() => {
    if (!folders) return;
    const exists = selected && folders.some((f) => f.name === selected.folder && f.files.some((x) => x.name === selected.file));
    if (exists) return;
    const first = folders.find((f) => f.files.length);
    setSelected(first ? { folder: first.name, file: first.files[0].name } : null);
  }, [folders, selected]);
  return [selected, setSelected] as const;
}
