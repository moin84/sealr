export function filterSecretEntries(values, query = "") {
  const normalized = query.trim().toLocaleLowerCase();
  return Object.entries(values)
    .filter(([key]) => key.toLocaleLowerCase().includes(normalized))
    .sort(([left], [right]) => left.localeCompare(right));
}
