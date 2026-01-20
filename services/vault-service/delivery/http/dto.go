package http

import "time"

type createRequest struct {
	Name      string     `json:"name"`
	Username  string     `json:"username"`
	Service   string     `json:"service"`
	Tags      []string   `json:"tags"`
	Secret    string     `json:"secret"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type updateRequest struct {
	Name      string     `json:"name"`
	Username  string     `json:"username"`
	Service   string     `json:"service"`
	Tags      []string   `json:"tags"`
	Secret    string     `json:"secret"`
	ExpiresAt *time.Time `json:"expires_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}
