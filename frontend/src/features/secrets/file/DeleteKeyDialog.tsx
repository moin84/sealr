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

type Props = { secretKey: string | null; onClose: () => void; onConfirm: (key: string) => void };

export function DeleteKeyDialog({ secretKey, onClose, onConfirm }: Props) {
  return (
    <AlertDialog open={!!secretKey} onOpenChange={(o) => !o && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete {secretKey}?</AlertDialogTitle>
          <AlertDialogDescription>You can undo this right after, or restore it later from History.</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={() => secretKey && onConfirm(secretKey)}>
            Delete
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
