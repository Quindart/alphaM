package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	alphamv1 "github.com/alpham/api/internal/grpc/gen/alpham/v1"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/secrets"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
)

func toAPIIntegration(v service.ProviderView) gen.Integration {
	fields := make([]gen.IntegrationField, 0, len(v.Schema.Fields))
	for _, f := range v.Schema.Fields {
		gf := gen.IntegrationField{Key: f.Key, Label: f.Label, Type: gen.IntegrationFieldType(f.Type), Required: f.Required}
		if f.Help != "" {
			h := f.Help
			gf.Help = &h
		}
		if f.Default != nil {
			d := f.Default
			gf.Default = &d
		}
		if len(f.Options) > 0 {
			o := f.Options
			gf.Options = &o
		}
		fields = append(fields, gf)
	}
	caps := v.Schema.Capabilities
	if caps == nil {
		caps = []string{}
	}
	out := gen.Integration{Id: v.Row.ID, Label: v.Row.Label, Category: v.Row.Category, Capabilities: caps,
		Fields: fields, Config: v.Config, Secrets: v.SecretLast4, Enabled: v.Row.Enabled,
		State: gen.IntegrationState(v.State), Health: gen.IntegrationHealth(v.Row.Health), LastError: v.Row.LastError}
	if v.Row.LastCheckedAt.Valid {
		t := v.Row.LastCheckedAt.Time
		out.LastCheckedAt = &t
	}
	if v.Row.LastLatencyMs.Valid {
		l := v.Row.LastLatencyMs.Int32
		out.LastLatencyMs = &l
	}
	return out
}

func (s *Server) integErr(c *gin.Context, err error) (problemResp, bool) {
	var ce *service.ConfigError
	switch {
	case err == nil:
		return problemResp{}, false
	case errors.As(err, &ce):
		return newProblem(reqID(c), http.StatusBadRequest, "invalid_config", ce.Error()), true
	case errors.Is(err, service.ErrProviderNotFound):
		return newProblem(reqID(c), http.StatusNotFound, "not_found", "provider not found"), true
	case errors.Is(err, secrets.ErrNotConfigured):
		return newProblem(reqID(c), http.StatusServiceUnavailable, "secrets_not_configured", "INTEGRATIONS_MASTER_KEY chưa được cấu hình"), true
	default:
		return s.internal(c, "integrations_failed", err), true
	}
}

func saveInput(b *gen.SaveIntegrationRequest) service.SaveInput {
	in := service.SaveInput{Enabled: b.Enabled}
	if b.Config != nil {
		in.Config = *b.Config
	}
	if b.Secrets != nil {
		in.Secrets = *b.Secrets
	}
	return in
}

func (s *Server) AdminListIntegrations(ctx context.Context, _ gen.AdminListIntegrationsRequestObject) (gen.AdminListIntegrationsResponseObject, error) {
	c := ctx.(*gin.Context)
	views, err := s.Integrations.List(c)
	if p, bad := s.integErr(c, err); bad {
		return p, nil
	}
	out := gen.IntegrationList{Items: make([]gen.Integration, 0, len(views))}
	for _, v := range views {
		out.Items = append(out.Items, toAPIIntegration(v))
	}
	return gen.AdminListIntegrations200JSONResponse(out), nil
}

func (s *Server) AdminSaveIntegration(ctx context.Context, req gen.AdminSaveIntegrationRequestObject) (gen.AdminSaveIntegrationResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	in := saveInput(req.Body)
	v, err := s.Integrations.Save(c, req.Id, actor.UserID, in)
	if p, bad := s.integErr(c, err); bad {
		return p, nil
	}
	changed := make([]string, 0, len(in.Secrets))
	for k := range in.Secrets {
		changed = append(changed, k)
	}
	s.audit(c, actor.UserID, "integration.save", req.Id, map[string]any{"enabled": v.Row.Enabled, "secret_fields": changed})
	return gen.AdminSaveIntegration200JSONResponse(toAPIIntegration(v)), nil
}

func (s *Server) AdminPatchIntegration(ctx context.Context, req gen.AdminPatchIntegrationRequestObject) (gen.AdminPatchIntegrationResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	v, err := s.Integrations.SetEnabled(c, req.Id, actor.UserID, req.Body.Enabled)
	if p, bad := s.integErr(c, err); bad {
		return p, nil
	}
	s.audit(c, actor.UserID, "integration.toggle", req.Id, map[string]any{"enabled": req.Body.Enabled})
	return gen.AdminPatchIntegration200JSONResponse(toAPIIntegration(v)), nil
}

// AdminTestIntegration returns only ok, latency_ms and error. The merged draft config
// holds plaintext secrets: it is sent to analysis and never returned, logged or audited.
func (s *Server) AdminTestIntegration(ctx context.Context, req gen.AdminTestIntegrationRequestObject) (gen.AdminTestIntegrationResponseObject, error) {
	c := ctx.(*gin.Context)
	actor, _ := middleware.CurrentSession(c)
	if s.Pipelines == nil {
		return s.unavailable(c, errAnalysisNotConfigured), nil
	}
	in := saveInput(req.Body)
	cfg, err := s.Integrations.Draft(c, req.Id, in)
	if p, bad := s.integErr(c, err); bad {
		return p, nil
	}
	b, _ := json.Marshal(cfg)
	octx, cancel := s.outgoing(c, 30*time.Second)
	defer cancel()
	res, err := s.Pipelines.TestProvider(octx, &alphamv1.TestProviderRequest{ProviderId: req.Id, ConfigJson: string(b)})
	if err != nil {
		return s.unavailable(c, err), nil
	}
	if len(in.Config) == 0 && len(in.Secrets) == 0 {
		if err := s.Integrations.RecordHealth(c, req.Id, res.Ok, res.LatencyMs, res.Error); err != nil {
			s.Log.Error("record provider health failed", "request_id", reqID(c), "err", err)
		}
	}
	s.audit(c, actor.UserID, "integration.test", req.Id, map[string]any{"ok": res.Ok})
	out := gen.TestIntegrationResult{Ok: res.Ok}
	if res.Ok {
		l := res.LatencyMs
		out.LatencyMs = &l
	}
	if res.Error != "" {
		e := res.Error
		out.Error = &e
	}
	return gen.AdminTestIntegration200JSONResponse(out), nil
}
