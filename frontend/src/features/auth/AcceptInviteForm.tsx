import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Field } from "@/components/form/Field";
import { FormError } from "@/components/form/FormError";
import { newPasswordFields, passwordsMatch } from "@/components/form/schemas";
import { AuthCard } from "@/components/layout/AuthCard";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { type S, api, call, errorMessage, roleLabel } from "@/lib/api";

const schema = z
  .object({ name: z.string().trim().min(1, "Enter your name").max(100), ...newPasswordFields })
  .refine(...passwordsMatch);

/** Account creation for an invitee: name and password only (email comes from the invite). */
export function AcceptInviteForm({ code, invite }: { code: string; invite: S["InvitationLookup"] }) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { name: "", password: "", confirm: "" } });
  const [error, setError] = useState<string | null>(null);
  const qc = useQueryClient();
  const navigate = useNavigate();
  const submit = form.handleSubmit(async ({ name, password }) => {
    setError(null);
    try {
      await call(api.POST("/api/v1/invitations/accept", { body: { code, name, password, client: "web" } }));
      await qc.invalidateQueries();
      navigate({ to: "/" });
    } catch (e) {
      setError(errorMessage(e));
    }
  });
  const e = form.formState.errors;
  return (
    <AuthCard title="Create your account" description={`Signing up as ${invite.email}`}>
      {invite.grants.length > 0 && (
        <div className="space-y-2 rounded-lg border bg-muted/40 p-3">
          <p className="text-xs font-medium text-muted-foreground">You'll get access to</p>
          {invite.grants.map((g) => (
            <div key={g.project_slug} className="flex items-center justify-between text-sm">
              <span>{g.project_name}</span>
              <Badge variant="secondary">{roleLabel[g.role]}</Badge>
            </div>
          ))}
        </div>
      )}
      <form onSubmit={submit} className="grid gap-4">
        <Field label="Your name" htmlFor="name" error={e.name}>
          <Input id="name" autoFocus autoComplete="name" {...form.register("name")} />
        </Field>
        <Field label="Password" htmlFor="password" error={e.password} hint="At least 12 characters">
          <Input id="password" type="password" autoComplete="new-password" {...form.register("password")} />
        </Field>
        <Field label="Confirm password" htmlFor="confirm" error={e.confirm}>
          <Input id="confirm" type="password" autoComplete="new-password" {...form.register("confirm")} />
        </Field>
        <FormError message={error} />
        <Button type="submit" disabled={form.formState.isSubmitting}>
          Create account
        </Button>
      </form>
    </AuthCard>
  );
}
