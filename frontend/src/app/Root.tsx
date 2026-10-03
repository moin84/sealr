import { useQuery } from "@tanstack/react-query";
import { Outlet, useLocation } from "@tanstack/react-router";
import { FullPage, NoAccess, PageSpinner } from "@/components/layout/FullPage";
import { q } from "@/lib/queries";

/** Until the super admin signs up, every page except /setup is "No access". */
export function Root() {
  const status = useQuery(q.status());
  const { pathname } = useLocation();
  if (status.isPending) return <PageSpinner />;
  if (status.isError)
    return (
      <FullPage>
        <p className="text-muted-foreground">Cannot reach the Sealr server.</p>
      </FullPage>
    );
  if (!status.data.initialized && pathname !== "/setup") return <NoAccess />;
  return <Outlet />;
}
