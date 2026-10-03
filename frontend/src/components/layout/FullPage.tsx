import { Loader2, ShieldX } from "lucide-react";

export function FullPage({ children }: { children: React.ReactNode }) {
  return <div className="flex min-h-svh items-center justify-center p-6">{children}</div>;
}

export function PageSpinner() {
  return (
    <FullPage>
      <Loader2 className="size-6 animate-spin text-muted-foreground" />
    </FullPage>
  );
}

export function NoAccess() {
  return (
    <FullPage>
      <div className="flex flex-col items-center gap-3 text-center">
        <ShieldX className="size-10 text-destructive" />
        <h1 className="text-2xl font-semibold">No access</h1>
      </div>
    </FullPage>
  );
}
