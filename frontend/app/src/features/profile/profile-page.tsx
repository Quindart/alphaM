import { Button } from "@/components/ui/button";
import { useAuthLogoutAll } from "@/lib/api/gen/auth/auth";
import { useSession } from "@/features/auth/use-session";

export function ProfilePage() {
  const { user } = useSession();
  const logoutAll = useAuthLogoutAll({ mutation: { onSuccess: () => location.assign("/app/login") } });
  if (!user) return null;
  return (
    <div className="max-w-md p-4">
      <h1 className="mb-3 text-base font-medium">Hồ sơ</h1>
      <dl className="grid grid-cols-[120px_1fr] gap-y-1 text-sm">
        <dt className="text-text-muted">Email</dt><dd>{user.email}</dd>
        <dt className="text-text-muted">Tên</dt><dd>{user.name}</dd>
        <dt className="text-text-muted">Vai trò</dt><dd>{user.role}</dd>
      </dl>
      <Button className="mt-4" size="sm" variant="outline" onClick={() => logoutAll.mutate()}>Đăng xuất mọi thiết bị</Button>
    </div>
  );
}
