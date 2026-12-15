import { Button } from "@/components/ui/button";
import { useAdminListAuditLogsInfinite } from "@/lib/api/gen/admin/admin";

const td = "h-6 border-b border-border px-2 text-sm";

export function AuditPage() {
  const q = useAdminListAuditLogsInfinite({ limit: 50 }, {
    query: { getNextPageParam: (p) => p.next_cursor ?? undefined, initialPageParam: undefined },
  });
  const rows = q.data?.pages.flatMap((p) => p.items) ?? [];
  return (
    <div className="p-4">
      <h1 className="mb-3 text-base font-medium">Nhật ký hệ thống</h1>
      <table className="w-full border-collapse">
        <tbody>
          {rows.map((r) => (
            <tr key={r.id}>
              <td className={`${td} num text-text-muted`}>{new Date(r.created_at).toLocaleString("vi-VN")}</td>
              <td className={td}>{r.action}</td>
              <td className={`${td} num text-xs text-text-muted`}>{r.actor_id}</td>
              <td className={`${td} num text-xs text-text-muted`}>{r.ip}</td>
              <td className={`${td} num text-xs text-text-muted`}>{JSON.stringify(r.metadata)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {q.hasNextPage && <Button className="mt-3" size="sm" variant="outline" onClick={() => q.fetchNextPage()}>Tải thêm</Button>}
    </div>
  );
}
