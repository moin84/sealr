import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import * as z from "zod/mini";
import { Field } from "@/components/form/Field";
import { FormError } from "@/components/form/FormError";
import { AuthCard } from "@/components/layout/AuthCard";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, call, errorMessage } from "@/lib/api";
import type { Account } from "./AccountStep";

const schema = z.object({
  organization: z.string().check(z.trim(), z.minLength(1, "Enter a name"), z.maxLength(100, "At most 100 characters")),
});

type Props = { code: string; account: Account; onBack: () => void };

export function OrganizationStep({ code, account, onBack }: Props) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { organization: "" } });
  const [error, setError] = useState<string | null>(null);
  const qc = useQueryClient();
  const navigate = useNavigate();
  const submit = form.handleSubmit(async ({ organization }) => {
    setError(null);
    try {
      await call(
        api.POST("/api/v1/setup", {
          body: {
            code,
            name: account.name,
            email: account.email,
            password: account.password,
            organization_name: organization,
            client: "web",
          },
        }),
      );
      await qc.invalidateQueries();
      navigate({ to: "/" });
    } catch (e) {
      setError(errorMessage(e));
    }
  });
  return (
    <AuthCard title="Name your organization">
      <form onSubmit={submit} className="grid gap-4">
        <Field label="Organization name" htmlFor="organization" error={form.formState.errors.organization}>
          <Input id="organization" autoFocus {...form.register("organization")} />
        </Field>
        <FormError message={error} />
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={onBack}>
            Back
          </Button>
          <Button type="submit" className="flex-1" disabled={form.formState.isSubmitting}>
            Finish setup
          </Button>
        </div>
      </form>
    </AuthCard>
  );
}
