package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const PageviewCollection = "pageviews"

// Pageview 是一条真实的前台页面浏览事件，由前端埋点上报，
// 与 access_logs（API 请求日志）分离，PV/UV 不再被接口调用次数污染。
type Pageview struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	VisitorID string             `bson:"visitor_id" json:"visitor_id"` // 前端生成的匿名访客 ID
	Path      string             `bson:"path" json:"path"`             // 前台路由路径，如 /article/xxx
	Referer   string             `bson:"referer" json:"referer"`       // 首次落地时的外部来源
	Internal  bool               `bson:"internal" json:"internal"`     // SPA 站内路由切换
	UA        string             `bson:"ua" json:"ua"`
	IP        string             `bson:"ip" json:"ip"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}
