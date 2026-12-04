package model

import "time"

const LoginLogCollection = "login_logs"

type LoginLog struct {
	ID        string    `bson:"_id" json:"id"`
	Username  string    `bson:"username" json:"username"`
	IP        string    `bson:"ip" json:"ip"`
	Location  string    `bson:"location,omitempty" json:"location,omitempty"`
	UserAgent string    `bson:"user_agent" json:"user_agent"`
	Success   bool      `bson:"success" json:"success"`
	Reason    string    `bson:"reason,omitempty" json:"reason,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}
