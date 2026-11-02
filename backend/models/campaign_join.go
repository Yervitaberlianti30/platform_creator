package models

import "time"

type CampaignJoin struct {
	IDJoin     int       `json:"id_join"`
	IDCampaign int       `json:"id_campaign"`
	IDUser     int       `json:"id_user"`
	Status     string    `json:"status"`
	JoinedAt   time.Time `json:"joined_at"`
}