package httptransport

import "github.com/nurcahyaari/github-cms/internal/port"

type LoginRequest struct {
	Login string `json:"login"`
	Token string `json:"token"`
}

type UserResponse struct {
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

func newUserResponse(u port.User) UserResponse {
	return UserResponse{Login: u.Login, Name: u.Name, AvatarURL: u.AvatarURL}
}
