import createClient from "openapi-fetch";
import type { components, paths } from "./schema";

export type S = components["schemas"];
export type Role = S["Role"];

// Same-origin only: the session is an httpOnly cookie the browser attaches
// itself; no token is ever visible to JavaScript.
export const api = createClient<paths>({ baseUrl: "", credentials: "same-origin" });

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

type Result<T> = { data?: T; error?: unknown; response: Response };

/** Awaits an openapi-fetch call and throws ApiError on failure. */
export async function call<T>(p: Promise<Result<T>>): Promise<T> {
  let res: Result<T>;
  try {
    res = await p;
  } catch {
    throw new ApiError(0, "Could not reach the server");
  }
  if (!res.response.ok) {
    const msg =
      (res.error as { error?: string } | undefined)?.error ??
      `Request failed (HTTP ${res.response.status})`;
    throw new ApiError(res.response.status, msg);
  }
  return res.data as T;
}

export function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

export const roleLabel: Record<Role, string> = {
  admin: "Admin",
  editor: "Can update & view",
  viewer: "View only",
};
