import type { QueryClient } from "@tanstack/react-query";
import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  lazyRouteComponent,
  redirect,
} from "@tanstack/react-router";
import { AppShell } from "@/components/layout/AppShell";
import { PageSpinner } from "@/components/layout/FullPage";
import { LoginPage } from "@/features/auth/LoginPage";
import { DashboardPage } from "@/features/dashboard/DashboardPage";
import { q } from "@/lib/queries";
import { Root } from "./Root";

type Ctx = { queryClient: QueryClient };

// Pages most visits never open load on demand, keeping the first download small.
const SetupPage = lazyRouteComponent(() => import("@/features/auth/SetupPage"), "SetupPage");
const InvitePage = lazyRouteComponent(() => import("@/features/auth/InvitePage"), "InvitePage");
const ProjectPage = lazyRouteComponent(() => import("@/features/project/ProjectPage"), "ProjectPage");
const AuditPage = lazyRouteComponent(() => import("@/features/audit/AuditPage"), "AuditPage");
const AccountPage = lazyRouteComponent(() => import("@/features/account/AccountPage"), "AccountPage");

async function isLoggedIn(qc: QueryClient) {
  try {
    await qc.ensureQueryData(q.me());
    return true;
  } catch {
    return false;
  }
}

const rootRoute = createRootRouteWithContext<Ctx>()({ component: Root });

const setupRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/setup",
  beforeLoad: async ({ context }) => {
    if ((await context.queryClient.ensureQueryData(q.status())).initialized) throw redirect({ to: "/" });
  },
  component: SetupPage,
});

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/login",
  beforeLoad: async ({ context }) => {
    const status = await context.queryClient.ensureQueryData(q.status());
    if (status.initialized && (await isLoggedIn(context.queryClient))) throw redirect({ to: "/" });
  },
  component: LoginPage,
});

const inviteRoute = createRoute({ getParentRoute: () => rootRoute, path: "/invite", component: InvitePage });

/** Layout for logged-in pages; redirects to /login without a session. */
const appRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: "app",
  beforeLoad: async ({ context }) => {
    const status = await context.queryClient.ensureQueryData(q.status());
    if (status.initialized && !(await isLoggedIn(context.queryClient))) throw redirect({ to: "/login" });
  },
  component: AppShell,
  pendingComponent: PageSpinner,
});

const routeTree = rootRoute.addChildren([
  setupRoute,
  loginRoute,
  inviteRoute,
  appRoute.addChildren([
    createRoute({ getParentRoute: () => appRoute, path: "/", component: DashboardPage }),
    createRoute({ getParentRoute: () => appRoute, path: "/projects/$slug", component: ProjectPage }),
    createRoute({ getParentRoute: () => appRoute, path: "/audit", component: AuditPage }),
    createRoute({ getParentRoute: () => appRoute, path: "/account", component: AccountPage }),
  ]),
]);

export function createAppRouter(queryClient: QueryClient) {
  return createRouter({ routeTree, context: { queryClient } });
}
