import { Logo } from "./Logo";

type Props = { title: string; description?: string; children: React.ReactNode };

/** Centered card layout used by the setup, login and invite pages. */
export function AuthCard({ title, description, children }: Props) {
  return (
    <div className="flex min-h-svh items-center justify-center bg-muted/30 p-6">
      <div className="fixed left-6 top-5">
        <Logo />
      </div>
      <div className="w-full max-w-sm space-y-6 rounded-xl border bg-background p-6 shadow-sm">
        <div className="space-y-1">
          <h1 className="text-xl font-semibold">{title}</h1>
          {description && <p className="text-sm text-muted-foreground">{description}</p>}
        </div>
        {children}
      </div>
    </div>
  );
}
