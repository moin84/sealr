import { useState } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useForm } from "react-hook-form";
import * as z from "zod/mini";
import { Field } from "@/components/form/Field";
import { required } from "@/components/form/schemas";
import { FormError } from "@/components/form/FormError";
import { AuthCard } from "@/components/layout/AuthCard";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, call, errorMessage } from "@/lib/api";

const schema = z.object({
  email: z.email("Enter a valid email"),
  password: required("Enter your password"),
});

export function LoginPage() {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { email: "", password: "" } });
  const [error, setError] = useState<string | null>(null);
  const qc = useQueryClient();
  const navigate = useNavigate();
  const submit = form.handleSubmit(async (v) => {
    setError(null);
    try {
      await call(api.POST("/api/v1/auth/login", { body: { ...v, client: "web" } }));
      await qc.invalidateQueries({ queryKey: ["me"] });
      navigate({ to: "/" });
    } catch (e) {
      setError(errorMessage(e));
    }
  });
  const e = form.formState.errors;
  return (
    <AuthCard title="Log in">
      <form onSubmit={submit} className="grid gap-4">
        <Field label="Email" htmlFor="email" error={e.email}>
          <Input id="email" type="email" autoFocus autoComplete="email" {...form.register("email")} />
        </Field>
        <Field label="Password" htmlFor="password" error={e.password}>
          <Input id="password" type="password" autoComplete="current-password" {...form.register("password")} />
        </Field>
        <FormError message={error} />
        <Button type="submit" disabled={form.formState.isSubmitting}>
          Log in
        </Button>
        <p className="text-center text-sm text-muted-foreground">
          Got an invitation?{" "}
          <Link to="/invite" className="text-foreground underline underline-offset-4">
            Join with your code
          </Link>
        </p>
      </form>
    </AuthCard>
  );
}
