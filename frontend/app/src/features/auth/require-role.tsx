import type { ReactNode } from "react";
import { useSession } from "./use-session";

export function RequireRole({ role, children }: { role: "admin" | "user"; children: ReactNode }) {
  const { user, isLoading } = useSession();
  if (isLoading) return null;
  if (!user || (role === "admin" && user.role !== "admin")) {
    return <div className="p-6 text-sm text-text-muted">Bạn không có quyền truy cập trang này.</div>;
  }
  return <>{children}</>;
}
