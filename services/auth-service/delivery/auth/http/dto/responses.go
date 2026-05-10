package dto

import "time"

type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	AccessExp    time.Time `json:"access_exp"`
	RefreshToken string    `json:"refresh_token"`
	RefreshExp   time.Time `json:"refresh_exp"`
}

type RefreshResponse struct {
	AccessToken  string    `json:"access_token"`
	AccessExp    time.Time `json:"access_exp"`
	RefreshToken string    `json:"refresh_token"`
	RefreshExp   time.Time `json:"refresh_exp"`
}
