import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import * as z from "zod/mini";
import { Field } from "@/components/form/Field";
import { required } from "@/components/form/schemas";
import { FormError } from "@/components/form/FormError";
import { AuthCard } from "@/components/layout/AuthCard";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { ApiError, api, call, errorMessage } from "@/lib/api";

const schema = z.object({ code: required("Enter the code") });

export function CodeStep({ onDone }: { onDone: (code: string) => void }) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { code: "" } });
  const [error, setError] = useState<string | null>(null);
  const submit = form.handleSubmit(async ({ code }) => {
    setError(null);
    try {
      await call(api.POST("/api/v1/setup/verify", { body: { code } }));
      onDone(code);
    } catch (e) {
      setError(e instanceof ApiError && e.status === 401 ? "wrong code, check again" : errorMessage(e));
    }
  });
  return (
    <AuthCard title="Set up Sealr" description="Enter the super admin code configured on the server.">
      <form onSubmit={submit} className="grid gap-4">
        <Field label="Super admin code" htmlFor="code" error={form.formState.errors.code}>
          <Input id="code" type="password" autoFocus autoComplete="off" {...form.register("code")} />
        </Field>
        <FormError message={error} />
        <Button type="submit" disabled={form.formState.isSubmitting}>
          Continue
        </Button>
      </form>
    </AuthCard>
  );
}
