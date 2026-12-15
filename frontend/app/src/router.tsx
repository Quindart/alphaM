import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";
import { AppLayout } from "@/features/shell/app-layout";
import { LoginPage } from "@/features/auth/login-page";
import { RequireRole } from "@/features/auth/require-role";
import { ProfilePage } from "@/features/profile/profile-page";
import { UsersPage } from "@/features/admin/users-page";
import { AuditPage } from "@/features/admin/audit-page";
import { SseDemoPage } from "@/features/system/sse-demo-page";

const root = createRootRoute();
const login = createRoute({ getParentRoute: () => root, path: "/login", component: LoginPage });
const shell = createRoute({ getParentRoute: () => root, id: "shell", component: AppLayout });
const profile = createRoute({ getParentRoute: () => shell, path: "/", component: ProfilePage });
const users = createRoute({ getParentRoute: () => shell, path: "/admin/users",
  component: () => <RequireRole role="admin"><UsersPage /></RequireRole> });
const audit = createRoute({ getParentRoute: () => shell, path: "/admin/audit",
  component: () => <RequireRole role="admin"><AuditPage /></RequireRole> });
const sse = createRoute({ getParentRoute: () => shell, path: "/system/sse-demo", component: SseDemoPage });

export const router = createRouter({
  routeTree: root.addChildren([login, shell.addChildren([profile, users, audit, sse])]),
  basepath: "/app",
});

declare module "@tanstack/react-router" {
  interface Register { router: typeof router }
}
