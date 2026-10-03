import { z } from "zod";

export const MIN_PASSWORD = 12;

export const passwordSchema = z.string().min(MIN_PASSWORD, `At least ${MIN_PASSWORD} characters`).max(256);

/** Password + confirmation fields; combine with `passwordsMatch`. */
export const newPasswordFields = { password: passwordSchema, confirm: z.string() };

/** Refinement for `.refine(...passwordsMatch)` on a schema with newPasswordFields. */
export const passwordsMatch: [(v: { password: string; confirm: string }) => boolean, { message: string; path: string[] }] = [
  (v) => v.password === v.confirm,
  { message: "Passwords do not match", path: ["confirm"] },
];
