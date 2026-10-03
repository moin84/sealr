import { useEffect, useState } from "react";
import { FormError } from "@/components/form/FormError";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

type Props = {
  open: boolean;
  title: string;
  description: string;
  placeholder: string;
  error: string | null;
  pending: boolean;
  onClose: () => void;
  onSubmit: (name: string) => void;
};

/** Asks for the name of a new folder or file. */
export function NameDialog({ open, title, description, placeholder, error, pending, onClose, onSubmit }: Props) {
  const [name, setName] = useState("");
  useEffect(() => {
    if (open) setName("");
  }, [open]);
  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            onSubmit(name.trim());
          }}
        >
          <DialogHeader>
            <DialogTitle>{title}</DialogTitle>
            <DialogDescription>{description}</DialogDescription>
          </DialogHeader>
          <div className="grid gap-1.5">
            <Label htmlFor="name">Name</Label>
            <Input id="name" autoFocus className="font-mono" placeholder={placeholder} value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <FormError message={error} />
          <DialogFooter>
            <Button type="submit" disabled={!name.trim() || pending}>
              Create
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
