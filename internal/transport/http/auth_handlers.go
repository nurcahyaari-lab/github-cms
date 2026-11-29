package httptransport

import (
	"fmt"
	"net/http"

	"github.com/gorilla/sessions"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// The cookie session name and the keys stored in it.
const (
	sessionName      = "github_cms"
	sessionKeyLogin  = "login"
	sessionKeyName   = "name"
	sessionKeyAvatar = "avatar"
)

// session returns the cookie session. A bad cookie gives a new, empty session.
func (s *Server) session(r *http.Request) *sessions.Session {
	sess, _ := s.Sessions.Get(r, sessionName)
	return sess
}

// handleLogin is POST /api/auth/login. It checks that the GitHub personal access
// token belongs to the given username, saves it, and signs the user in.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	user, err := s.AuthService.Login(r.Context(), req.Login, req.Token)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}

	sess := s.session(r)
	sess.Values[sessionKeyLogin] = user.Login
	sess.Values[sessionKeyName] = user.Name
	sess.Values[sessionKeyAvatar] = user.AvatarURL
	if err := sess.Save(r, w); err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}
	response.Json(w, response.SetData(newUserResponse(user)))
}

// handleLogout is POST /api/auth/logout. The saved token stays on the server.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	sess := s.session(r)
	sess.Options.MaxAge = -1
	if err := sess.Save(r, w); err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}
	response.Json(w, response.SetMessage[any]("signed out"))
}

// handleMe is GET /api/me. It returns the signed in user.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	sess := s.session(r)
	name, _ := sess.Values[sessionKeyName].(string)
	avatar, _ := sess.Values[sessionKeyAvatar].(string)
	user := port.User{Login: loginFromContext(r.Context()), Name: name, AvatarURL: avatar}
	response.Json(w, response.SetData(newUserResponse(user)))
}
