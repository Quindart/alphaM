import { QueryClient } from "@tanstack/react-query";
import { ApiError, setUnauthorizedHandler } from "./api/fetcher";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: { staleTime: 30_000, retry: (n, e) => !(e instanceof ApiError && e.status < 500) && n < 2 },
  },
});

setUnauthorizedHandler(() => {
  queryClient.clear();
  if (!location.pathname.startsWith("/app/login")) {
    location.assign(`/app/login?redirect_to=${encodeURIComponent(location.pathname)}`);
  }
});
