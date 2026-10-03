import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import * as z from "zod/mini";
import { Field } from "@/components/form/Field";
import { nameSchema, newPasswordFields, passwordsMatch } from "@/components/form/schemas";
import { AuthCard } from "@/components/layout/AuthCard";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

const schema = z
  .object({ name: nameSchema, email: z.email("Enter a valid email"), ...newPasswordFields })
  .check(passwordsMatch);

export type Account = z.infer<typeof schema>;

export function AccountStep({ onDone }: { onDone: (a: Account) => void }) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { name: "", email: "", password: "", confirm: "" } });
  const e = form.formState.errors;
  return (
    <AuthCard title="Create the super admin" description="This account manages the whole organization.">
      <form onSubmit={form.handleSubmit(onDone)} className="grid gap-4">
        <Field label="Your name" htmlFor="name" error={e.name} hint="Shown to your team">
          <Input id="name" autoFocus autoComplete="name" {...form.register("name")} />
        </Field>
        <Field label="Email" htmlFor="email" error={e.email}>
          <Input id="email" type="email" autoComplete="email" {...form.register("email")} />
        </Field>
        <Field label="Password" htmlFor="password" error={e.password} hint="At least 12 characters">
          <Input id="password" type="password" autoComplete="new-password" {...form.register("password")} />
        </Field>
        <Field label="Confirm password" htmlFor="confirm" error={e.confirm}>
          <Input id="confirm" type="password" autoComplete="new-password" {...form.register("confirm")} />
        </Field>
        <Button type="submit">Continue</Button>
      </form>
    </AuthCard>
  );
}
