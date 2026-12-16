import { apiErrorFromResponse } from "@/lib/api/fetcher";
import type { Attachment } from "@/lib/api/gen/model";

/** Multipart upload (the generated client forces a JSON content type, so this stays hand-written). */
export async function uploadAttachment(file: File, signal?: AbortSignal): Promise<Attachment> {
  const body = new FormData();
  body.append("file", file, file.name);
  const res = await fetch("/api/v1/chat/attachments", { method: "POST", body, credentials: "include", signal });
  if (!res.ok) throw await apiErrorFromResponse(res);
  return (await res.json()) as Attachment;
}

export const ACCEPT = "image/png,image/jpeg,image/webp,application/pdf";
export const MAX_FILES = 5;
