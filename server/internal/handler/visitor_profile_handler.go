package handler

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
)

type nameCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// GetVisitorProfile returns visitor profile analytics for the last N days:
// browser / OS / device distribution and new-vs-returning visitors,
// mined from pageview User-Agent strings and anonymous visitor ids.
// GET /api/admin/stats/visitor-profile?days=30
func (h *StatHandler) GetVisitorProfile(c *gin.Context) {
	ctx := c.Request.Context()
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days <= 0 || days > 90 {
		days = 30
	}
	windowStart := time.Now().AddDate(0, 0, -days)

	// 1) 按 UA 字符串聚合（去重后通常只有几十到几百种），在 Go 侧解析归类
	uaCursor, err := h.db.Collection(model.PageviewCollection).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$ua"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	})
	if err != nil {
		response.Error(c, 500, response.ErrCodeInternal, "获取访客画像失败")
		return
	}
	defer uaCursor.Close(ctx)
	var uaGroups []struct {
		UA    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	uaCursor.All(ctx, &uaGroups)

	browsers := map[string]int64{}
	oses := map[string]int64{}
	devices := map[string]int64{}
	var total int64
	for _, g := range uaGroups {
		total += g.Count
		browsers[classifyBrowser(g.UA)] += g.Count
		oses[classifyOS(g.UA)] += g.Count
		devices[classifyDevice(g.UA)] += g.Count
	}

	// 2) 按访客 ID 聚合首末次访问时间：窗口内活跃且首次访问早于窗口 → 回访
	vidCursor, err := h.db.Collection(model.PageviewCollection).Aggregate(ctx, mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$visitor_id"},
			{Key: "first", Value: bson.D{{Key: "$min", Value: "$created_at"}}},
			{Key: "last", Value: bson.D{{Key: "$max", Value: "$created_at"}}},
		}}},
	})
	if err != nil {
		response.Error(c, 500, response.ErrCodeInternal, "获取访客画像失败")
		return
	}
	defer vidCursor.Close(ctx)
	var vidGroups []struct {
		ID    string    `bson:"_id"`
		First time.Time `bson:"first"`
		Last  time.Time `bson:"last"`
	}
	vidCursor.All(ctx, &vidGroups)

	var newVisitors, returningVisitors int64
	for _, v := range vidGroups {
		if v.Last.Before(windowStart) {
			continue // 窗口内不活跃
		}
		if v.First.Before(windowStart) {
			returningVisitors++
		} else {
			newVisitors++
		}
	}

	response.Success(c, gin.H{
		"days":  days,
		"total": total,
		"browsers": topCounts(browsers, 6),
		"oses":     topCounts(oses, 6),
		"devices":  topCounts(devices, 4),
		"visitors": gin.H{"new": newVisitors, "returning": returningVisitors},
	})
}

func topCounts(m map[string]int64, limit int) []nameCount {
	list := make([]nameCount, 0, len(m))
	for k, v := range m {
		list = append(list, nameCount{Name: k, Count: v})
	}
	// 简单选择排序取前 N（数据量极小）
	for i := 0; i < len(list) && i < limit; i++ {
		max := i
		for j := i + 1; j < len(list); j++ {
			if list[j].Count > list[max].Count {
				max = j
			}
		}
		list[i], list[max] = list[max], list[i]
	}
	if len(list) > limit {
		list = list[:limit]
	}
	return list
}

var (
	reWechat = regexp.MustCompile(`MicroMessenger`)
	reEdg    = regexp.MustCompile(`Edg(e|A|iOS)?/`)
	reOpera  = regexp.MustCompile(`OPR/|Opera`)
	reFirefx = regexp.MustCompile(`Firefox/`)
	reSeznam = regexp.MustCompile(`SznBrowser/`)
	reChrome = regexp.MustCompile(`Chrome/`)
	reSafari = regexp.MustCompile(`Safari/`)
)

func classifyBrowser(ua string) string {
	switch {
	case reWechat.MatchString(ua):
		return "微信内置"
	case reEdg.MatchString(ua):
		return "Edge"
	case reOpera.MatchString(ua):
		return "Opera"
	case reFirefx.MatchString(ua):
		return "Firefox"
	case reSeznam.MatchString(ua):
		return "Seznam"
	case reChrome.MatchString(ua):
		return "Chrome"
	case reSafari.MatchString(ua):
		return "Safari"
	default:
		return "其他"
	}
}

var (
	reWindows = regexp.MustCompile(`Windows NT|Windows Phone`)
	reMacOS   = regexp.MustCompile(`Macintosh|Mac OS X`)
	reIOS     = regexp.MustCompile(`iPhone|iPad|iPod`)
	reAndroid = regexp.MustCompile(`Android`)
	reLinux   = regexp.MustCompile(`Linux|X11`)
)

func classifyOS(ua string) string {
	switch {
	case reWindows.MatchString(ua):
		return "Windows"
	case reIOS.MatchString(ua):
		return "iOS"
	case reAndroid.MatchString(ua):
		return "Android"
	case reMacOS.MatchString(ua):
		return "macOS"
	case reLinux.MatchString(ua):
		return "Linux"
	default:
		return "其他"
	}
}

func classifyDevice(ua string) string {
	lower := strings.ToLower(ua)
	switch {
	case strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet"):
		return "平板"
	case strings.Contains(lower, "mobi") || strings.Contains(lower, "iphone") || strings.Contains(lower, "android"):
		return "手机"
	default:
		return "桌面"
	}
}
