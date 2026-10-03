import { useQuery } from "@tanstack/react-query";
import { Link, Outlet } from "@tanstack/react-router";
import { FolderKey, ScrollText } from "lucide-react";
import { q } from "@/lib/queries";
import { Logo } from "./Logo";
import { OrgBadge } from "./OrgBadge";
import { UserMenu } from "./UserMenu";

const navLink =
  "flex items-center gap-1.5 rounded-md px-2 py-1 text-muted-foreground hover:text-foreground [&.active]:text-foreground";

/** Header and page frame for logged-in pages. */
export function AppShell() {
  const me = useQuery(q.me());
  if (!me.data) return null;
  const { user, organization_name } = me.data;
  return (
    <div className="min-h-svh bg-muted/30">
      <header className="sticky top-0 z-10 border-b bg-background/95 backdrop-blur">
        <div className="mx-auto flex h-14 max-w-7xl items-center gap-4 px-4">
          <Link to="/" className="flex items-center">
            <Logo />
          </Link>
          <OrgBadge name={organization_name} />
          <nav className="ml-2 flex items-center gap-1 text-sm">
            <Link to="/" className={navLink} activeOptions={{ exact: true }}>
              <FolderKey className="size-3.5" /> Projects
            </Link>
            {user.is_super_admin && (
              <Link to="/audit" className={navLink}>
                <ScrollText className="size-3.5" /> Audit log
              </Link>
            )}
          </nav>
          <div className="ml-auto">
            <UserMenu user={user} />
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-7xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  );
}
