import { Link, Outlet } from "@tanstack/react-router";
import { LogOut } from "lucide-react";
import { useAuthLogout } from "@/lib/api/gen/auth/auth";
import { useSession } from "@/features/auth/use-session";

const nav = "px-3 py-1.5 text-sm text-text-muted hover:text-text [&.active]:text-text";

export function AppLayout() {
  const { user, isAdmin } = useSession();
  const logout = useAuthLogout({ mutation: { onSuccess: () => location.assign("/app/login") } });
  return (
    <div className="flex h-full flex-col">
      <header className="flex h-10 items-center gap-2 border-b border-border px-3">
        <img src="/app/logo.png" alt="" className="h-5 w-5" />
        <span className="mr-4 text-sm font-medium">AlphaM</span>
        <Link to="/" className={nav}>Hồ sơ</Link>
        {isAdmin && <Link to="/admin/users" className={nav}>Người dùng</Link>}
        {isAdmin && <Link to="/admin/audit" className={nav}>Nhật ký</Link>}
        <Link to="/system/sse-demo" className={nav}>SSE demo</Link>
        <div className="ml-auto flex items-center gap-3 text-xs text-text-muted">
          <span>{user?.email}</span>
          <button aria-label="Đăng xuất" onClick={() => logout.mutate()} className="hover:text-text">
            <LogOut size={14} strokeWidth={1.5} />
          </button>
        </div>
      </header>
      <main className="min-h-0 flex-1 overflow-auto"><Outlet /></main>
    </div>
  );
}
