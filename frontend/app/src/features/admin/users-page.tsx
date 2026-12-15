import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { getAdminListUsersInfiniteQueryKey, useAdminListUsersInfinite, useAdminUpdateUser } from "@/lib/api/gen/admin/admin";
import { ApiError } from "@/lib/api/fetcher";

const th = "h-6 border-b border-border px-2 text-left text-xs font-normal text-text-muted";
const td = "h-6 border-b border-border px-2 text-sm";

export function UsersPage() {
  const qc = useQueryClient();
  const q = useAdminListUsersInfinite({ limit: 50 }, {
    query: { getNextPageParam: (p) => p.next_cursor ?? undefined, initialPageParam: undefined },
  });
  const update = useAdminUpdateUser({
    mutation: {
      onSuccess: () => qc.invalidateQueries({ queryKey: getAdminListUsersInfiniteQueryKey() }),
      onError: (e) => toast.error(e instanceof ApiError ? e.message : "Cập nhật thất bại"),
    },
  });
  const rows = q.data?.pages.flatMap((p) => p.items) ?? [];
  return (
    <div className="p-4">
      <h1 className="mb-3 text-base font-medium">Người dùng</h1>
      <table className="w-full border-collapse">
        <thead><tr><th className={th}>Email</th><th className={th}>Tên</th><th className={th}>Vai trò</th><th className={th}>Trạng thái</th><th className={th} /></tr></thead>
        <tbody>
          {rows.map((u) => (
            <tr key={u.id}>
              <td className={td}>{u.email}</td>
              <td className={td}>{u.name}</td>
              <td className={td}>
                <select
                  aria-label={`Vai trò ${u.email}`}
                  className="bg-transparent text-sm"
                  value={u.role}
                  onChange={(e) => update.mutate({ id: u.id, data: { role: e.target.value as "admin" | "user" } })}
                >
                  <option value="user">user</option><option value="admin">admin</option>
                </select>
              </td>
              <td className={td}>{u.status === "active" ? "Hoạt động" : "Đã khóa"}</td>
              <td className={`${td} text-right`}>
                <Button size="sm" variant="ghost"
                  onClick={() => update.mutate({ id: u.id, data: { status: u.status === "active" ? "disabled" : "active" } })}>
                  {u.status === "active" ? "Khóa" : "Mở khóa"}
                </Button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {q.hasNextPage && <Button className="mt-3" size="sm" variant="outline" onClick={() => q.fetchNextPage()}>Tải thêm</Button>}
    </div>
  );
}
