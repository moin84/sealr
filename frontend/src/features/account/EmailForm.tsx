import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import * as z from "zod/mini";
import { Field } from "@/components/form/Field";
import { required } from "@/components/form/schemas";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { type S, api, call, errorMessage } from "@/lib/api";
import { SettingsCard } from "./SettingsCard";
import { useUserUpdated } from "./useUserUpdated";

const schema = z.object({
  email: z.email("Enter a valid email"),
  current_password: required("Enter your current password"),
});

export function EmailForm({ user }: { user: S["User"] }) {
  const form = useForm({
    resolver: zodResolver(schema),
    defaultValues: { email: user.email, current_password: "" },
  });
  const updated = useUserUpdated();
  const e = form.formState.errors;
  const submit = form.handleSubmit(async (body) => {
    try {
      const u = await call(api.PUT("/api/v1/me/email", { body }));
      updated(u);
      form.reset({ email: u.email, current_password: "" });
      toast.success("Email updated");
    } catch (err) {
      toast.error(errorMessage(err));
    }
  });
  return (
    <SettingsCard title="Email" description="Used to log in. Each email can belong to only one account.">
      <form onSubmit={submit} className="grid gap-4 sm:max-w-md">
        <Field label="Email" htmlFor="email" error={e.email}>
          <Input id="email" type="email" autoComplete="email" {...form.register("email")} />
        </Field>
        <Field label="Current password" htmlFor="email-password" error={e.current_password}>
          <Input id="email-password" type="password" autoComplete="current-password" {...form.register("current_password")} />
        </Field>
        <Button type="submit" className="justify-self-start" disabled={form.formState.isSubmitting}>
          Change email
        </Button>
      </form>
    </SettingsCard>
  );
}
