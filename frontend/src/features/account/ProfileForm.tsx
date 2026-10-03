import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import * as z from "zod/mini";
import { Field } from "@/components/form/Field";
import { nameSchema } from "@/components/form/schemas";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { type S, api, call, errorMessage } from "@/lib/api";
import { SettingsCard } from "./SettingsCard";
import { useUserUpdated } from "./useUserUpdated";

const schema = z.object({ name: nameSchema });

export function ProfileForm({ user }: { user: S["User"] }) {
  const form = useForm({ resolver: zodResolver(schema), defaultValues: { name: user.name } });
  const updated = useUserUpdated();
  const submit = form.handleSubmit(async ({ name }) => {
    try {
      const u = await call(api.PATCH("/api/v1/me", { body: { name } }));
      updated(u);
      form.reset({ name: u.name });
      toast.success("Name updated");
    } catch (e) {
      toast.error(errorMessage(e));
    }
  });
  return (
    <SettingsCard title="Name" description="Shown in the header and to people you share projects with.">
      <form onSubmit={submit} className="grid gap-4 sm:max-w-md">
        <Field label="Name" htmlFor="name" error={form.formState.errors.name}>
          <Input id="name" autoComplete="name" {...form.register("name")} />
        </Field>
        <Button type="submit" className="justify-self-start" disabled={!form.formState.isDirty || form.formState.isSubmitting}>
          Save name
        </Button>
      </form>
    </SettingsCard>
  );
}
