import { useGetMe } from "@/lib/api/gen/me/me";

export function useSession() {
  const q = useGetMe({ query: { retry: false } });
  return { user: q.data, isLoading: q.isLoading, isAdmin: q.data?.role === "admin" };
}
