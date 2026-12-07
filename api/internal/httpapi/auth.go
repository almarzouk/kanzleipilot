package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/almarzouk/kanzleipilot/api/internal/service"
)

type SessionOut struct {
	SetCookie []http.Cookie `header:"Set-Cookie"`
	Body      *service.MeDTO
}

type LoginIn struct {
	UserAgent string `header:"User-Agent"`
	Body      struct {
		Email    string `json:"email" format:"email" maxLength:"200"`
		Password string `json:"password" minLength:"1" maxLength:"256"`
	}
}

type DemoLoginIn struct {
	UserAgent string `header:"User-Agent"`
	Body      struct {
		Role string `json:"role" enum:"berater,sachbearbeiter,sekretariat,mandant"`
	}
}

type RefreshIn struct {
	UserAgent string `header:"User-Agent"`
	Refresh   string `cookie:"kp_rt"`
}

type MetaOut struct {
	Version   string `json:"version"`
	DemoMode  bool   `json:"demo_mode"`
	DemoReset string `json:"demo_reset" doc:"Uhrzeit des nächtlichen Zurücksetzens (Europe/Berlin)"`
}

func (s *Server) cookies(sess *service.Session) []http.Cookie {
	return []http.Cookie{
		{Name: accessCookie, Value: sess.AccessToken, Path: "/", Expires: sess.AccessExpiry, HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode},
		{Name: refreshCookie, Value: sess.RefreshToken, Path: refreshPath, Expires: sess.RefreshExpiry, HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteStrictMode},
	}
}

func (s *Server) clearCookies() []http.Cookie {
	past := time.Unix(0, 0)
	return []http.Cookie{
		{Name: accessCookie, Value: "", Path: "/", Expires: past, MaxAge: -1, HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode},
		{Name: refreshCookie, Value: "", Path: refreshPath, Expires: past, MaxAge: -1, HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteStrictMode},
	}
}

func (s *Server) sessionOut(ctx context.Context, sess *service.Session) (*SessionOut, error) {
	p, err := s.svc.PrincipalFromToken(ctx, sess.AccessToken)
	if err != nil {
		return nil, fail(ctx, err)
	}
	me, err := s.svc.Me(ctx, *p)
	if err != nil {
		return nil, fail(ctx, err)
	}
	return &SessionOut{SetCookie: s.cookies(sess), Body: me}, nil
}

func (s *Server) registerAuth(api huma.API) {
	huma.Register(api, public(op(http.MethodGet, "/meta", "getMeta", "Systeminformationen (Demo-Modus, Version)", "System")),
		func(ctx context.Context, _ *struct{}) (*Out[MetaOut], error) {
			return ok(MetaOut{Version: Version, DemoMode: s.cfg.DemoMode, DemoReset: s.cfg.DemoResetAt})
		})

	huma.Register(api, public(op(http.MethodPost, "/auth/login", "login", "Anmelden", "Auth")),
		func(ctx context.Context, in *LoginIn) (*SessionOut, error) {
			if err := s.loginLimit.check("login:" + clientIP(ctx)); err != nil {
				return nil, err
			}
			sess, err := s.svc.Login(ctx, in.Body.Email, in.Body.Password, clientIP(ctx), in.UserAgent)
			if err != nil {
				return nil, fail(ctx, err)
			}
			return s.sessionOut(ctx, sess)
		})

	huma.Register(api, public(op(http.MethodPost, "/auth/demo", "demoLogin", "Als Demo-Rolle anmelden (nur im Demo-Modus)", "Auth")),
		func(ctx context.Context, in *DemoLoginIn) (*SessionOut, error) {
			if err := s.loginLimit.check("demo:" + clientIP(ctx)); err != nil {
				return nil, err
			}
			sess, err := s.svc.DemoLogin(ctx, in.Body.Role, in.UserAgent)
			if err != nil {
				return nil, fail(ctx, err)
			}
			return s.sessionOut(ctx, sess)
		})

	huma.Register(api, public(op(http.MethodPost, "/auth/refresh", "refreshSession", "Sitzung verlängern (Refresh-Cookie)", "Auth")),
		func(ctx context.Context, in *RefreshIn) (*SessionOut, error) {
			if err := s.loginLimit.check("refresh:" + clientIP(ctx)); err != nil {
				return nil, err
			}
			sess, err := s.svc.Refresh(ctx, in.Refresh, in.UserAgent)
			if err != nil {
				return &SessionOut{SetCookie: s.clearCookies()}, newProblem(401, "session_expired", "Die Sitzung ist abgelaufen. Bitte melden Sie sich erneut an.")
			}
			return s.sessionOut(ctx, sess)
		})

	type logoutOut struct {
		SetCookie []http.Cookie `header:"Set-Cookie"`
	}
	huma.Register(api, noContent(public(op(http.MethodPost, "/auth/logout", "logout", "Abmelden", "Auth"))),
		func(ctx context.Context, in *RefreshIn) (*logoutOut, error) {
			s.svc.Logout(ctx, in.Refresh)
			return &logoutOut{SetCookie: s.clearCookies()}, nil
		})

	huma.Register(api, op(http.MethodGet, "/auth/me", "getMe", "Angemeldeter Benutzer mit Berechtigungen", "Auth"),
		func(ctx context.Context, _ *struct{}) (*Out[*service.MeDTO], error) {
			p, err := auth(ctx)
			if err != nil {
				return nil, err
			}
			me, err := s.svc.Me(ctx, p)
			return wrap(ctx, me, err)
		})

	huma.Register(api, op(http.MethodPatch, "/auth/me", "updateMe", "Eigenes Profil ändern", "Auth"),
		func(ctx context.Context, in *struct{ Body service.ProfileInput }) (*Out[service.UserDTO], error) {
			p, err := auth(ctx)
			if err != nil {
				return nil, err
			}
			u, err := s.svc.UpdateProfile(ctx, p, in.Body)
			return wrap(ctx, u, err)
		})

	type pwIn struct {
		Body struct {
			Current string `json:"current" minLength:"1" maxLength:"256"`
			New     string `json:"new" minLength:"12" maxLength:"256"`
		}
	}
	huma.Register(api, noContent(op(http.MethodPost, "/auth/password", "changePassword", "Passwort ändern (meldet alle Sitzungen ab)", "Auth")),
		func(ctx context.Context, in *pwIn) (*struct{}, error) {
			p, err := auth(ctx)
			if err != nil {
				return nil, err
			}
			if err := s.loginLimit.check("pw:" + p.UserID.String()); err != nil {
				return nil, err
			}
			return done(ctx, s.svc.ChangePassword(ctx, p, in.Body.Current, in.Body.New))
		})
}
