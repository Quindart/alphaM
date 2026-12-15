export type Problem = { type?: string; title?: string; status?: number; detail?: string; code?: string; request_id?: string };

export class ApiError extends Error {
  constructor(public status: number, public problem: Problem) {
    super(problem.detail || problem.title || `HTTP ${status}`);
  }
}

let onUnauthorized: () => void = () => {};
export const setUnauthorizedHandler = (fn: () => void) => { onUnauthorized = fn; };

export async function customFetch<T>(url: string, init: RequestInit): Promise<T> {
  // Browsers attach Origin on non-GET fetches; the API's CSRF check relies on it, so never strip it.
  const res = await fetch(url, { ...init, credentials: "include", headers: { "Content-Type": "application/json", ...init.headers } });
  if (res.status === 204) return undefined as T;
  const isJson = (res.headers.get("Content-Type") || "").includes("json");
  const body = isJson ? await res.json() : await res.text();
  if (!res.ok) {
    if (res.status === 401) onUnauthorized();
    throw new ApiError(res.status, isJson ? (body as Problem) : { status: res.status, detail: String(body) });
  }
  return body as T;
}

export default customFetch;
