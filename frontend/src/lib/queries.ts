import { queryOptions } from "@tanstack/react-query";
import { api, call } from "./api";

export type FileRef = { slug: string; folder: string; file: string };

const filePath = (f: FileRef) => ({ slug: f.slug, folder: f.folder, file: f.file });

export const q = {
  status: () =>
    queryOptions({
      queryKey: ["status"],
      queryFn: () => call(api.GET("/api/v1/status")),
      staleTime: Infinity,
    }),
  me: () =>
    queryOptions({
      queryKey: ["me"],
      queryFn: () => call(api.GET("/api/v1/me")),
      retry: false,
      staleTime: 60_000,
    }),
  projects: () =>
    queryOptions({
      queryKey: ["projects"],
      queryFn: async () => (await call(api.GET("/api/v1/projects"))).projects,
    }),
  project: (slug: string) =>
    queryOptions({
      queryKey: ["project", slug],
      queryFn: () => call(api.GET("/api/v1/projects/{slug}", { params: { path: { slug } } })),
      retry: false,
    }),
  folders: (slug: string) =>
    queryOptions({
      queryKey: ["project", slug, "folders"],
      queryFn: async () =>
        (await call(api.GET("/api/v1/projects/{slug}/folders", { params: { path: { slug } } }))).folders,
    }),
  members: (slug: string) =>
    queryOptions({
      queryKey: ["project", slug, "members"],
      queryFn: async () =>
        (await call(api.GET("/api/v1/projects/{slug}/members", { params: { path: { slug } } }))).members,
    }),
  users: () =>
    queryOptions({
      queryKey: ["users"],
      queryFn: async () => (await call(api.GET("/api/v1/users"))).users,
    }),
  invitations: () =>
    queryOptions({
      queryKey: ["invitations"],
      queryFn: async () => (await call(api.GET("/api/v1/invitations"))).invitations,
    }),
  secrets: (f: FileRef) =>
    queryOptions({
      queryKey: ["file", f.slug, f.folder, f.file, "secrets"],
      queryFn: () =>
        call(
          api.GET("/api/v1/projects/{slug}/folders/{folder}/files/{file}/secrets", {
            params: { path: filePath(f) },
          }),
        ),
      // Never keep decrypted secrets around longer than needed.
      gcTime: 0,
    }),
  commits: (f: FileRef) =>
    queryOptions({
      queryKey: ["file", f.slug, f.folder, f.file, "commits"],
      queryFn: async () =>
        (
          await call(
            api.GET("/api/v1/projects/{slug}/folders/{folder}/files/{file}/commits", {
              params: { path: filePath(f), query: { limit: 100 } },
            }),
          )
        ).commits,
    }),
  commit: (f: FileRef, commitId: string) =>
    queryOptions({
      queryKey: ["file", f.slug, f.folder, f.file, "commit", commitId],
      queryFn: () =>
        call(
          api.GET("/api/v1/projects/{slug}/folders/{folder}/files/{file}/commits/{commitId}", {
            params: { path: { ...filePath(f), commitId } },
          }),
        ),
      gcTime: 0,
    }),
  keyHistory: (f: FileRef, key: string) =>
    queryOptions({
      queryKey: ["file", f.slug, f.folder, f.file, "key", key],
      queryFn: () =>
        call(
          api.GET("/api/v1/projects/{slug}/folders/{folder}/files/{file}/secrets/{key}/history", {
            params: { path: { ...filePath(f), key } },
          }),
        ),
      gcTime: 0,
    }),
  audit: () =>
    queryOptions({
      queryKey: ["audit"],
      queryFn: async () => (await call(api.GET("/api/v1/audit", { params: { query: { limit: 300 } } }))).entries,
    }),
};
