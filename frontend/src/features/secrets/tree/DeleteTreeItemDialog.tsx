import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import type { TreeItem } from "./useTreeMutations";

type Props = { item: TreeItem | null; onClose: () => void; onConfirm: (item: TreeItem) => void };

/** Confirms permanent deletion of a folder or file and its history. */
export function DeleteTreeItemDialog({ item, onClose, onConfirm }: Props) {
  const what = item?.file ? `${item.folder}/${item.file}` : `folder ${item?.folder}`;
  return (
    <AlertDialog open={!!item} onOpenChange={(o) => !o && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete {what}?</AlertDialogTitle>
          <AlertDialogDescription>
            This permanently deletes {item?.file ? "the file" : "every file in it"}, all its secrets and their history. This cannot be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={() => item && onConfirm(item)}>
            Delete permanently
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
