package handler

import (
	"context"
	"errors"
	"net/http"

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
		return newProblem(reqID(c), http.StatusInternalServerError, "oauth_begin_failed", err.Error()), nil
	}
	return redirectResp{location: u}, nil
}

func (s *Server) AuthGoogleCallback(ctx context.Context, req gen.AuthGoogleCallbackRequestObject) (gen.AuthGoogleCallbackResponseObject, error) {
	c := ctx.(*gin.Context)
	id, redirectTo, err := s.Google.Finish(c, req.Params.Code, req.Params.State)
	if err != nil {
		code := "oauth_failed"
		switch {
		case errors.Is(err, auth.ErrInvalidState):
			code = "invalid_state"
		case errors.Is(err, auth.ErrEmailNotVerified):
			code = "email_not_verified"
		}
		return newProblem(reqID(c), http.StatusBadRequest, code, "đăng nhập thất bại"), nil
	}
	sess, _, err := s.AuthSvc.Login(c, id, c.ClientIP(), c.Request.UserAgent())
	if errors.Is(err, service.ErrUserDisabled) {
		return newProblem(reqID(c), http.StatusForbidden, "user_disabled", "tài khoản đã bị khóa"), nil
	}
	if err != nil {
		return newProblem(reqID(c), http.StatusInternalServerError, "login_failed", err.Error()), nil
	}
	return redirectResp{location: redirectTo, cookies: []*http.Cookie{s.sessionCookie(sess.ID, int(s.Cfg.SessionMaxAge.Seconds()))}}, nil
}

func (s *Server) AuthLogout(ctx context.Context, _ gen.AuthLogoutRequestObject) (gen.AuthLogoutResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	if err := s.Sessions.Delete(c, sess.ID); err != nil {
		s.Log.Error("logout: delete session", "err", err)
	}
	s.audit(c, sess.UserID, "logout", sess.UserID, nil)
	return noContentResp{cookies: []*http.Cookie{s.sessionCookie("", -1)}}, nil
}

func (s *Server) AuthLogoutAll(ctx context.Context, _ gen.AuthLogoutAllRequestObject) (gen.AuthLogoutAllResponseObject, error) {
	c := ctx.(*gin.Context)
	sess, _ := middleware.CurrentSession(c)
	if err := s.Sessions.DeleteAllForUser(c, sess.UserID); err != nil {
		s.Log.Error("logout_all: delete sessions", "err", err)
	}
	s.audit(c, sess.UserID, "logout_all", sess.UserID, nil)
	return noContentResp{cookies: []*http.Cookie{s.sessionCookie("", -1)}}, nil
}
