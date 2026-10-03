import { useQuery } from "@tanstack/react-query";
import { UserRound } from "lucide-react";
import { PageHeader } from "@/components/layout/PageHeader";
import { q } from "@/lib/queries";
import { EmailForm } from "./EmailForm";
import { PasswordForm } from "./PasswordForm";
import { ProfileForm } from "./ProfileForm";

export function AccountPage() {
  const me = useQuery(q.me());
  if (!me.data) return null;
  const { user } = me.data;
  return (
    <div className="space-y-6">
      <PageHeader icon={UserRound} title="Account" description="Your name, login email and password." />
      <div className="grid max-w-3xl gap-6">
        <ProfileForm key={user.name} user={user} />
        <EmailForm key={user.email} user={user} />
        <PasswordForm />
      </div>
    </div>
  );
}
