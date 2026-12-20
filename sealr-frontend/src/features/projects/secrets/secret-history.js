export function describeHistoryEvent(event, memberNames) {
  const target = memberNames.get(event.Target) || event.Target?.slice(0, 12) || "";
  if (event.Kind === "create") return "Project created";
  if (event.Kind === "snapshot") return `${event.Environment} secrets updated`;
  if (event.Kind === "grant") return `Access granted to ${target} as ${event.Role}`;
  if (event.Kind === "role") return `${target} role changed to ${event.Role}`;
  if (event.Kind === "remove") return `${target} removed; project key rotated`;
  return `${event.Kind} event`;
}
