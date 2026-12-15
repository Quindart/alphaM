export type Problem = { type?: string; title?: string; status?: number; detail?: string; code?: string; request_id?: string };

export class ApiError extends Error {
  constructor(public status: number, public problem: Problem) {
    super(problem.detail || problem.title || `HTTP ${status}`);
  }
}

let onUnauthorized: () => void = () => {};
export const setUnauthorizedHandler = (fn: () => void) => { onUnauthorized = fn; };

function isProblem(v: unknown): v is Problem {
  if (typeof v !== "object" || v === null) return false;
  const p = v as Record<string, unknown>;
  return typeof p.status === "number" && typeof p.code === "string";
}

/**
 * Builds an ApiError from a non-OK response. A 401 triggers the unauthorized
 * hook first, before the body is read, so malformed bodies cannot swallow it.
 */
export async function apiErrorFromResponse(res: Response): Promise<ApiError> {
  if (res.status === 401) onUnauthorized();
  const fallback: Problem = { status: res.status, title: res.statusText, code: `http_${res.status}` };
  try {
    const body: unknown = JSON.parse(await res.text());
    return new ApiError(res.status, isProblem(body) ? body : fallback);
  } catch {
    return new ApiError(res.status, fallback);
  }
}

export async function customFetch<T>(url: string, init: RequestInit): Promise<T> {
  // Browsers attach Origin on non-GET fetches; the API's CSRF check relies on it, so never strip it.
  const res = await fetch(url, { ...init, credentials: "include", headers: { "Content-Type": "application/json", ...init.headers } });
  if (!res.ok) throw await apiErrorFromResponse(res);
  if (res.status === 204 || res.headers.get("Content-Length") === "0") return undefined as T;
  const text = await res.text();
  if (text === "") return undefined as T;
  if ((res.headers.get("Content-Type") || "").includes("json")) return JSON.parse(text) as T;
  return text as T;
}

export default customFetch;
