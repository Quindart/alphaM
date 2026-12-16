package handler

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"

	"github.com/alpham/api/internal/auth"
	"github.com/alpham/api/internal/handler/gen"
	"github.com/alpham/api/internal/middleware"
	"github.com/alpham/api/internal/service"
	"github.com/gin-gonic/gin"
)

func (s *Server) AuthGoogleLogin(ctx context.Context, req gen.AuthGoogleLoginRequestObject) (gen.AuthGoogleLoginResponseObject, error) {
	c := ctx.(*gin.Context)
	redirectTo := ""
	if req.Params.RedirectTo != nil {
		redirectTo = *req.Params.RedirectTo
	}
	u, err := s.Google.Begin(c, redirectTo)
	if err != nil {
		return s.internal(c, "oauth_begin_failed", err), nil
	}
	var cookies []*http.Cookie
	if pu, perr := url.Parse(u); perr == nil {
		cookies = append(cookies, s.oauthCookie(pu.Query().Get("state"), oauthCookieMaxAge))
	}
	return redirectResp{location: u, cookies: cookies}, nil
}

func (s *Server) AuthGoogleCallback(ctx context.Context, req gen.AuthGoogleCallbackRequestObject) (gen.AuthGoogleCallbackResponseObject, error) {
	c := ctx.(*gin.Context)
	// Login CSRF: the state must be bound to the browser that started the flow.
	// The cookie is single-use: always cleared, whatever the outcome.
	clearOAuth := s.oauthCookie("", -1)
	bound, cerr := c.Cookie(oauthCookieName)
	if cerr != nil || bound == "" || subtle.ConstantTimeCompare([]byte(bound), []byte(req.Params.State)) != 1 {
		p := newProblem(reqID(c), http.StatusBadRequest, "invalid_state", "đăng nhập thất bại")
		p.cookies = []*http.Cookie{clearOAuth}
		return p, nil
	}
	id, redirectTo, err := s.Google.Finish(c, req.Params.Code, req.Params.State)
	if err != nil {
		code := "oauth_failed"
		switch {
		case errors.Is(err, auth.ErrInvalidState):
			code = "invalid_state"
		case errors.Is(err, auth.ErrEmailNotVerified):
			code = "email_not_verified"
		}
		p := newProblem(reqID(c), http.StatusBadRequest, code, "đăng nhập thất bại")
		p.cookies = []*http.Cookie{clearOAuth}
		return p, nil
	}
	sess, _, err := s.AuthSvc.Login(c, id, c.ClientIP(), c.Request.UserAgent())
	if errors.Is(err, service.ErrUserDisabled) {
		p := newProblem(reqID(c), http.StatusForbidden, "user_disabled", "tài khoản đã bị khóa")
		p.cookies = []*http.Cookie{clearOAuth}
		return p, nil
	}
	if errors.Is(err, service.ErrEmailConflict) {
		s.Log.Warn("login email conflict", "request_id", reqID(c), "err", err)
		p := newProblem(reqID(c), http.StatusConflict, "email_conflict", "email đã được liên kết với một tài khoản khác")
		p.cookies = []*http.Cookie{clearOAuth}
		return p, nil
	}
	if err != nil {
		p := s.internal(c, "login_failed", err)
		p.cookies = []*http.Cookie{clearOAuth}
		return p, nil
	}
	return redirectResp{location: redirectTo, cookies: []*http.Cookie{clearOAuth, s.sessionCookie(sess.ID, int(s.Cfg.SessionMaxAge.Seconds()))}}, nil
}

func (s *Server) AuthLogout(ctx context.Context, _ gen.AuthLogoutRequestObject) (gen.AuthLogoutResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	if err := s.Sessions.Delete(c, sess.ID); err != nil {
		return s.internal(c, "revoke_failed", err), nil
	}
	s.audit(c, sess.UserID, "logout", sess.UserID, nil)
	return noContentResp{cookies: []*http.Cookie{s.sessionCookie("", -1)}}, nil
}

func (s *Server) AuthLogoutAll(ctx context.Context, _ gen.AuthLogoutAllRequestObject) (gen.AuthLogoutAllResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	if err := s.Sessions.DeleteAllForUser(c, sess.UserID); err != nil {
		return s.internal(c, "revoke_failed", err), nil
	}
	s.audit(c, sess.UserID, "logout_all", sess.UserID, nil)
	return noContentResp{cookies: []*http.Cookie{s.sessionCookie("", -1)}}, nil
}
