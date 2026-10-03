import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import * as z from "zod/mini";
import { toast } from "sonner";
import { Field } from "@/components/form/Field";
import { newPasswordFields, passwordsMatch, required } from "@/components/form/schemas";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { api, call, errorMessage } from "@/lib/api";
import { SettingsCard } from "./SettingsCard";

const schema = z
  .object({ current: required("Enter your current password"), ...newPasswordFields })
  .check(passwordsMatch);

const empty = { current: "", password: "", confirm: "" };

export function PasswordForm() {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: empty });
  const e = form.formState.errors;
  const submit = form.handleSubmit(async ({ current, password }) => {
    try {
      await call(api.PUT("/api/v1/me/password", { body: { current_password: current, new_password: password } }));
      form.reset(empty);
      toast.success("Password changed. Other devices were signed out.");
    } catch (err) {
      toast.error(errorMessage(err));
    }
  });
  return (
    <SettingsCard title="Password" description="Changing it signs you out everywhere except this browser.">
      <form onSubmit={submit} className="grid gap-4 sm:max-w-md">
        <Field label="Current password" htmlFor="current" error={e.current}>
          <Input id="current" type="password" autoComplete="current-password" {...form.register("current")} />
        </Field>
        <Field label="New password" htmlFor="password" error={e.password} hint="At least 12 characters">
          <Input id="password" type="password" autoComplete="new-password" {...form.register("password")} />
        </Field>
        <Field label="Confirm new password" htmlFor="confirm" error={e.confirm}>
          <Input id="confirm" type="password" autoComplete="new-password" {...form.register("confirm")} />
        </Field>
        <Button type="submit" className="justify-self-start" disabled={form.formState.isSubmitting}>
          Change password
        </Button>
      </form>
    </SettingsCard>
  );
}
