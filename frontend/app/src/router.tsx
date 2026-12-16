import { createRootRoute, createRoute, createRouter, useParams } from "@tanstack/react-router";
import { AppLayout } from "@/features/shell/app-layout";
import { LoginPage } from "@/features/auth/login-page";
import { RequireRole } from "@/features/auth/require-role";
import { ProfilePage } from "@/features/profile/profile-page";
import { UsersPage } from "@/features/admin/users-page";
import { AuditPage } from "@/features/admin/audit-page";
import { SseDemoPage } from "@/features/system/sse-demo-page";
import { ChatPage } from "@/features/chat/layout/chat-page";
import { LLMKeysPage } from "@/features/admin/llm-keys/llm-keys-page";
import { PipelinesListPage } from "@/features/pipelines/PipelinesListPage";
import { PipelineEditorPage } from "@/features/pipelines/PipelineEditorPage";
import { IntegrationsPage } from "@/features/integrations/IntegrationsPage";

const root = createRootRoute();
const login = createRoute({ getParentRoute: () => root, path: "/login", component: LoginPage });
const shell = createRoute({ getParentRoute: () => root, id: "shell", component: AppLayout });
const profile = createRoute({ getParentRoute: () => shell, path: "/", component: ProfilePage });
const users = createRoute({ getParentRoute: () => shell, path: "/admin/users",
  component: () => <RequireRole role="admin"><UsersPage /></RequireRole> });
const audit = createRoute({ getParentRoute: () => shell, path: "/admin/audit",
  component: () => <RequireRole role="admin"><AuditPage /></RequireRole> });
const chat = createRoute({ getParentRoute: () => shell, path: "/chat", component: ChatPage,
  validateSearch: (s: Record<string, unknown>): { c?: string } => (typeof s.c === "string" && s.c ? { c: s.c } : {}) });
const llmKeys = createRoute({ getParentRoute: () => shell, path: "/admin/integrations/anthropic",
  component: () => <RequireRole role="admin"><LLMKeysPage /></RequireRole> });
const pipelines = createRoute({ getParentRoute: () => shell, path: "/admin/pipelines",
  component: () => <RequireRole role="admin"><PipelinesListPage /></RequireRole> });
function PipelineEditorRoute() {
  const { id } = useParams({ from: "/shell/admin/pipelines/$id" });
  return <RequireRole role="admin"><PipelineEditorPage id={id} /></RequireRole>;
}
const pipelineEditor = createRoute({ getParentRoute: () => shell, path: "/admin/pipelines/$id", component: PipelineEditorRoute });
const integrations = createRoute({ getParentRoute: () => shell, path: "/admin/integrations",
  component: () => <RequireRole role="admin"><IntegrationsPage /></RequireRole> });
const sse = createRoute({ getParentRoute: () => shell, path: "/system/sse-demo", component: SseDemoPage });

export const router = createRouter({
  routeTree: root.addChildren([login, shell.addChildren([profile, chat, users, audit, llmKeys, pipelines, pipelineEditor, integrations, sse])]),
  basepath: "/app",
});

declare module "@tanstack/react-router" {
  interface Register { router: typeof router }
}
