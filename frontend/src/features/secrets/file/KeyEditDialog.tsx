import { useEffect, useState } from "react";
import { FormError } from "@/components/form/FormError";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

const KEY_RE = /^[A-Za-z_][A-Za-z0-9_.-]*$/;

export type Editing = { mode: "add" } | { mode: "edit"; key: string; value: string };

type Props = {
  editing: Editing | null;
  existingKeys: Set<string>;
  pending: boolean;
  onClose: () => void;
  onSave: (key: string, value: string, message: string) => Promise<unknown>;
};

/** Add a new key, or edit an existing key's value. */
export function KeyEditDialog({ editing, existingKeys, pending, onClose, onSave }: Props) {
  const isEdit = editing?.mode === "edit";
  const [key, setKey] = useState("");
  const [value, setValue] = useState("");
  const [message, setMessage] = useState("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!editing) return;
    setKey(editing.mode === "edit" ? editing.key : "");
    setValue(editing.mode === "edit" ? editing.value : "");
    setMessage("");
    setError(null);
  }, [editing]);

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!KEY_RE.test(key)) return setError("Keys start with a letter or _ and contain only letters, digits, _ . -");
    if (!isEdit && existingKeys.has(key)) return setError(`${key} already exists; edit it instead`);
    onSave(key, value, message).then(onClose, () => {});
  };

  return (
    <Dialog open={!!editing} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <form onSubmit={submit} className="grid gap-4">
          <DialogHeader>
            <DialogTitle>{isEdit ? `Edit ${key}` : "Add a key"}</DialogTitle>
            <DialogDescription>The value is encrypted before it is stored.</DialogDescription>
          </DialogHeader>
          {!isEdit && (
            <div className="grid gap-1.5">
              <Label htmlFor="key">Key</Label>
              <Input id="key" autoFocus className="font-mono" placeholder="DATABASE_URL" value={key} onChange={(e) => setKey(e.target.value.trim())} />
            </div>
          )}
          <div className="grid gap-1.5">
            <Label htmlFor="value">Value</Label>
            <Textarea id="value" autoFocus={isEdit} className="min-h-24 font-mono text-xs" spellCheck={false} autoComplete="off" value={value} onChange={(e) => setValue(e.target.value)} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="message">Change note (optional)</Label>
            <Input id="message" placeholder="e.g. rotate after incident" value={message} onChange={(e) => setMessage(e.target.value)} />
          </div>
          <FormError message={error} />
          <DialogFooter>
            <Button type="submit" disabled={!key || pending}>
              {isEdit ? "Save" : "Add"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
