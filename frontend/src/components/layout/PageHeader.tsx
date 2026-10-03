import type { LucideIcon } from "lucide-react";

type Props = {
  icon: LucideIcon;
  title: string;
  description: string;
  actions?: React.ReactNode;
};

/** Page title with an icon tile, in the display font. */
export function PageHeader({ icon: Icon, title, description, actions }: Props) {
  return (
    <div className="flex flex-wrap items-center gap-4">
      <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-linear-to-br from-indigo-500 to-violet-600 text-white shadow-md shadow-indigo-500/25">
        <Icon className="size-5" />
      </div>
      <div className="min-w-0">
        <h1 className="font-heading text-3xl font-bold tracking-tight">{title}</h1>
        <p className="font-heading text-[0.95rem] text-muted-foreground">{description}</p>
      </div>
      {actions && <div className="ml-auto flex gap-2">{actions}</div>}
    </div>
  );
}
