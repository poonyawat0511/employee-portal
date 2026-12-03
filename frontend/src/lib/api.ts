import type { History, Profile, Skill } from "./types";

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, { credentials: "include", ...init });

  if (!res.ok) {
    if (
      res.status === 401 &&
      typeof window !== "undefined" &&
      !window.location.pathname.startsWith("/login")
    ) {
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination
      window.location.href = "/login";
    }
    let code = "unknown_error";
    let message = res.statusText || "Request failed";
    try {
      const body = await res.json();
      if (body?.error) {
        code = body.error.code ?? code;
        message = body.error.message ?? message;
      }
    } catch {
      // non-JSON error body
    }
    throw new ApiError(res.status, code, message);
  }

  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const json = (method: string, body: unknown): RequestInit => ({
  method,
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify(body),
});

export const login = (code: string, password: string) =>
  api<{ id: number }>("/api/auth/login", json("POST", { code, password }));

export const logout = () => api<void>("/api/auth/logout", { method: "POST" });

export const getMe = () => api<Profile>("/api/me");

export const updateContact = (
  field: "phone" | "email" | "address",
  value: string,
) => api<Profile>(`/api/me/contact/${field}`, json("PUT", { value }));

export const uploadPhoto = (file: File) => {
  const form = new FormData();
  form.append("photo", file);
  return api<Profile>("/api/me/photo", { method: "PUT", body: form });
};

export const getSkills = () => api<Skill[]>("/api/skills");

export const setSkills = (skillIds: number[]) =>
  api<Skill[]>("/api/me/skills", json("PUT", { skillIds }));

export const getHistory = () => api<History>("/api/me/history");
