import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { type Role, roleLabel } from "@/lib/api";

const ROLES: Role[] = ["admin", "editor", "viewer"];

type Props = { value: Role; onChange: (r: Role) => void; id?: string };

export function RoleSelect({ value, onChange, id }: Props) {
  return (
    <Select value={value} onValueChange={(v) => onChange(v as Role)}>
      <SelectTrigger id={id} className="w-44">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {ROLES.map((r) => (
          <SelectItem key={r} value={r}>
            {roleLabel[r]}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
