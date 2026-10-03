import { useEffect, useState } from "react";
import { Field } from "@/components/form/Field";
import { FormError } from "@/components/form/FormError";
import { AuthCard } from "@/components/layout/AuthCard";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { type S, api, call, errorMessage } from "@/lib/api";
import { AcceptInviteForm } from "./AcceptInviteForm";

// The code travels in the URL fragment (#code=...), which browsers never
// send to the server or leak through the Referer header.
function codeFromHash() {
  return new URLSearchParams(window.location.hash.slice(1)).get("code") ?? "";
}

export function InvitePage() {
  const [code, setCode] = useState(codeFromHash);
  const [invite, setInvite] = useState<S["InvitationLookup"] | null>(null);
  const [error, setError] = useState<string | null>(null);

  const lookup = async (c: string) => {
    setError(null);
    try {
      setInvite(await call(api.POST("/api/v1/invitations/lookup", { body: { code: c.trim() } })));
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  useEffect(() => {
    const c = codeFromHash();
    if (!c) return;
    history.replaceState(null, "", window.location.pathname); // drop the code from the address bar
    void lookup(c);
  }, []);

  if (invite) return <AcceptInviteForm code={code.trim()} invite={invite} />;
  return (
    <AuthCard title="Join your team" description="Enter the invitation code you received.">
      <form
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          void lookup(code);
        }}
      >
        <Field label="Invitation code" htmlFor="code">
          <Input id="code" autoFocus autoComplete="off" value={code} onChange={(e) => setCode(e.target.value)} />
        </Field>
        <FormError message={error} />
        <Button type="submit" disabled={!code.trim()}>
          Continue
        </Button>
      </form>
    </AuthCard>
  );
}
