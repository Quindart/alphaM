// The server only accepts redirect_to that is "/app" or starts with "/app/".
function safeRedirect(v: string | null): string {
  return v && (v === "/app" || v.startsWith("/app/")) ? v : "/app";
}

export function LoginPage() {
  const redirect = safeRedirect(new URLSearchParams(location.search).get("redirect_to"));
  return (
    <div className="flex h-full items-center justify-center">
      <div className="w-80 border border-border bg-surface p-6">
        <img src="/app/logo.png" alt="AlphaM" className="mb-6 h-8 w-8" />
        <h1 className="mb-1 text-base font-medium">Đăng nhập AlphaM</h1>
        <p className="mb-6 text-xs text-text-muted">Dùng tài khoản Google được cấp quyền.</p>
        <a
          href={`/api/v1/auth/google/login?redirect_to=${encodeURIComponent(redirect)}`}
          className="block w-full rounded-sm bg-primary py-2 text-center text-sm font-medium text-bg"
        >
          Tiếp tục với Google
        </a>
      </div>
    </div>
  );
}
