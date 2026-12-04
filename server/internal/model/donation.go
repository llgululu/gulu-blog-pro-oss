package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const DonationCollection = "donations"

// Donation 是一条捐赠/赞赏记录，按捐赠者名字去重（同名新记录覆盖旧的）。
type Donation struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Amount    float64            `bson:"amount" json:"amount"` // 金额（元），可为 0
	Message   string             `bson:"message,omitempty" json:"message,omitempty"`
	DonatedAt string             `bson:"donated_at,omitempty" json:"donated_at,omitempty"` // YYYY-MM-DD，可选
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// DonationInput 是创建/更新的 DTO。
type DonationInput struct {
	Name      string  `json:"name" binding:"required"`
	Amount    float64 `json:"amount"`
	Message   string  `json:"message"`
	DonatedAt string  `json:"donated_at"`
}
