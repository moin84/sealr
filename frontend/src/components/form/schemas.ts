// Zod Mini: the same validation as classic Zod at a fraction of the bundle size.
import * as z from "zod/mini";

export const MIN_PASSWORD = 12;

/** A non-empty string, e.g. a password typed to log in. */
export const required = (message: string) => z.string().check(z.minLength(1, message));

export const passwordSchema = z
  .string()
  .check(z.minLength(MIN_PASSWORD, `At least ${MIN_PASSWORD} characters`), z.maxLength(256));

/** Password + confirmation fields; combine with `passwordsMatch`. */
export const newPasswordFields = { password: passwordSchema, confirm: z.string() };

/** Check for `.check(passwordsMatch)` on an object with newPasswordFields. */
export const passwordsMatch = z.refine<{ password: string; confirm: string }>((v) => v.password === v.confirm, {
  message: "Passwords do not match",
  path: ["confirm"],
});

/** A person's display name, as the server accepts it. */
export const nameSchema = z
  .string()
  .check(z.trim(), z.minLength(1, "Enter your name"), z.maxLength(100, "At most 100 characters"));
