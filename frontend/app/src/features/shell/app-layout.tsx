import { useEffect } from "react";
import { Link, Outlet, useLocation, useNavigate } from "@tanstack/react-router";
import { LogOut, MessageSquare } from "lucide-react";
import { useAuthLogout } from "@/lib/api/gen/auth/auth";
import { useSession } from "@/features/auth/use-session";
import { ChatDock } from "@/features/chat/layout/chat-dock";
import { useDock } from "@/features/chat/layout/dock-store";

const nav = "px-3 py-1.5 text-sm text-text-muted hover:text-text [&.active]:text-text";

export function AppLayout() {
  const { user, isAdmin } = useSession();
  const logout = useAuthLogout({ mutation: { onSuccess: () => location.assign("/app/login") } });
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const dockOpen = useDock((s) => s.open);
  const toggleDock = useDock((s) => s.toggle);
  const onChatPage = pathname === "/chat" || pathname.endsWith("/app/chat");

  // ⌘J toggles the AI dock (not on the full chat page); ⌘⇧O opens a new conversation.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const mod = e.metaKey || e.ctrlKey;
      if (mod && !e.shiftKey && e.key.toLowerCase() === "j" && !onChatPage) { e.preventDefault(); toggleDock(); }
      if (mod && e.shiftKey && e.key.toLowerCase() === "o") { e.preventDefault(); void navigate({ to: "/chat", search: {} }); }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [navigate, onChatPage, toggleDock]);

  return (
    <div className="flex h-full flex-col">
      <header className="flex h-10 shrink-0 items-center gap-2 border-b border-border px-3">
        <img src="/app/logo.png" alt="" className="h-5 w-5" />
        <span className="mr-4 text-sm font-medium">AlphaM</span>
        <Link to="/chat" search={{}} className={nav}>Trợ lý AI</Link>
        <Link to="/" className={nav}>Hồ sơ</Link>
        {isAdmin && <Link to="/admin/users" className={nav}>Người dùng</Link>}
        {isAdmin && <Link to="/admin/audit" className={nav}>Nhật ký</Link>}
        {isAdmin && <Link to="/admin/integrations/anthropic" className={nav}>Khóa AI</Link>}
        {isAdmin && <Link to="/admin/pipelines" className={nav}>Pipeline</Link>}
        {isAdmin && <Link to="/admin/integrations" className={nav}>Nguồn dữ liệu</Link>}
        <div className="ml-auto flex items-center gap-3 text-xs text-text-muted">
          {!onChatPage && (
            <button aria-label="Trợ lý AI (⌘J)" aria-pressed={dockOpen} title="Trợ lý AI (⌘J)" onClick={toggleDock}
              className={`hover:text-text ${dockOpen ? "text-text" : ""}`}>
              <MessageSquare size={14} strokeWidth={1.5} />
            </button>
          )}
          <span>{user?.email}</span>
          <button aria-label="Đăng xuất" onClick={() => logout.mutate()} className="hover:text-text">
            <LogOut size={14} strokeWidth={1.5} />
          </button>
        </div>
      </header>
      <div className="flex min-h-0 flex-1">
        <main className={`min-h-0 min-w-0 flex-1 ${onChatPage ? "overflow-hidden" : "overflow-auto"}`}><Outlet /></main>
        {dockOpen && !onChatPage && <ChatDock />}
      </div>
    </div>
  );
}
