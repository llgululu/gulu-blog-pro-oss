package main

import (
	"context"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/config"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/database"
)

func main() {
	_ = godotenv.Load("../.env")
	if os.Getenv("JWT_SECRET") == "" {
		_ = godotenv.Load()
	}

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	ctx := context.Background()
	if err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDBName); err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}
	defer database.Disconnect(ctx)

	db := database.GetDB()

	// Clear existing data (except users - admin is seeded by the app)
	log.Info().Msg("Clearing existing data...")
	clearCollections(ctx, db)

	// Seed in order: categories & tags first (articles reference them)
	categoryIDs := seedCategories(ctx, db)
	tagNames := seedTags(ctx, db)
	articleIDs := seedArticles(ctx, db, categoryIDs, tagNames)
	seedComments(ctx, db, articleIDs)
	seedSiteConfig(ctx, db)
	seedNavMenus(ctx, db)

	log.Info().Msg("All seed data inserted successfully!")
}

func clearCollections(ctx context.Context, db *mongo.Database) {
	collections := []string{"categories", "tags", "articles", "comments", "site_config", "statistics_daily", "access_logs", "nav_menus", "login_logs", "columns"}
	for _, name := range collections {
		db.Collection(name).Drop(ctx)
	}
}

// ---------- Categories ----------

func seedCategories(ctx context.Context, db *mongo.Database) map[string]primitive.ObjectID {
	now := time.Now()
	categories := []bson.M{
		{
			"_id":           mustParseID("60d5ec49f1b2c3a1b4e5f001"),
			"name":          "前端开发",
			"slug":          "frontend",
			"description":   "HTML、CSS、JavaScript、Vue、React 等前端技术分享",
			"article_count": int64(4),
			"sort_order":    1,
			"created_at":    now.Add(-30 * 24 * time.Hour),
			"updated_at":    now,
		},
		{
			"_id":           mustParseID("60d5ec49f1b2c3a1b4e5f002"),
			"name":          "后端开发",
			"slug":          "backend",
			"description":   "Go、Node.js、Python、数据库等后端技术探讨",
			"article_count": int64(3),
			"sort_order":    2,
			"created_at":    now.Add(-28 * 24 * time.Hour),
			"updated_at":    now,
		},
		{
			"_id":           mustParseID("60d5ec49f1b2c3a1b4e5f003"),
			"name":          "DevOps",
			"slug":          "devops",
			"description":   "Docker、Kubernetes、CI/CD、自动化运维",
			"article_count": int64(2),
			"sort_order":    3,
			"created_at":    now.Add(-25 * 24 * time.Hour),
			"updated_at":    now,
		},
		{
			"_id":           mustParseID("60d5ec49f1b2c3a1b4e5f004"),
			"name":          "生活随笔",
			"slug":          "life",
			"description":   "技术之外的生活感悟与随笔",
			"article_count": int64(1),
			"sort_order":    4,
			"created_at":    now.Add(-20 * 24 * time.Hour),
			"updated_at":    now,
		},
		{
			"_id":           mustParseID("60d5ec49f1b2c3a1b4e5f005"),
			"name":          "开源项目",
			"slug":          "open-source",
			"description":   "开源项目介绍与源码解析",
			"article_count": int64(2),
			"sort_order":    5,
			"created_at":    now.Add(-15 * 24 * time.Hour),
			"updated_at":    now,
		},
	}

	coll := db.Collection("categories")
	docs := make([]interface{}, len(categories))
	for i, c := range categories {
		docs[i] = c
	}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed categories")
	}
	log.Info().Int("count", len(categories)).Msg("Categories seeded")

	ids := make(map[string]primitive.ObjectID)
	for _, c := range categories {
		ids[c["slug"].(string)] = c["_id"].(primitive.ObjectID)
	}
	return ids
}

// ---------- Tags ----------

func seedTags(ctx context.Context, db *mongo.Database) map[string]int64 {
	now := time.Now()
	tags := []bson.M{
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f101"), "name": "Vue.js", "slug": "vuejs", "article_count": int64(3), "created_at": now.Add(-30 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f102"), "name": "React", "slug": "react", "article_count": int64(2), "created_at": now.Add(-28 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f103"), "name": "TypeScript", "slug": "typescript", "article_count": int64(3), "created_at": now.Add(-27 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f104"), "name": "Go", "slug": "golang", "article_count": int64(3), "created_at": now.Add(-26 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f105"), "name": "MongoDB", "slug": "mongodb", "article_count": int64(2), "created_at": now.Add(-25 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f106"), "name": "Docker", "slug": "docker", "article_count": int64(2), "created_at": now.Add(-24 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f107"), "name": "CSS", "slug": "css", "article_count": int64(2), "created_at": now.Add(-23 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f108"), "name": "性能优化", "slug": "performance", "article_count": int64(2), "created_at": now.Add(-22 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f109"), "name": "Node.js", "slug": "nodejs", "article_count": int64(1), "created_at": now.Add(-21 * 24 * time.Hour), "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f10a"), "name": "开源", "slug": "open-source", "article_count": int64(2), "created_at": now.Add(-20 * 24 * time.Hour), "updated_at": now},
	}

	coll := db.Collection("tags")
	docs := make([]interface{}, len(tags))
	for i, t := range tags {
		docs[i] = t
	}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed tags")
	}
	log.Info().Int("count", len(tags)).Msg("Tags seeded")

	counts := make(map[string]int64)
	for _, t := range tags {
		counts[t["name"].(string)] = t["article_count"].(int64)
	}
	return counts
}

// ---------- Articles ----------

func seedArticles(ctx context.Context, db *mongo.Database, categoryIDs map[string]primitive.ObjectID, tagNames map[string]int64) map[string]primitive.ObjectID {
	now := time.Now()
	frontendID := categoryIDs["frontend"]
	backendID := categoryIDs["backend"]
	devopsID := categoryIDs["devops"]
	lifeID := categoryIDs["life"]
	opensourceID := categoryIDs["open-source"]

	futureTime := now.Add(7 * 24 * time.Hour) // for scheduled articles

	articles := []bson.M{
		// ---- Published articles (front page content) ----
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f201"),
			"title":     "Vue 3 组合式 API 完全指南",
			"slug":      "vue3-composition-api-guide",
			"summary":   "深入理解 Vue 3 组合式 API 的设计理念、核心概念和最佳实践，从 setup 函数到自定义 Hooks 的全面解析。",
			"content_md": articleVue3CompositionAPI(),
			"content_html": "<h2>什么是组合式 API</h2><p>组合式 API（Composition API）是 Vue 3 中引入的一组 API，它允许我们使用函数的方式来组织组件逻辑。</p><h3>核心优势</h3><ul><li>更好的逻辑复用</li><li>更灵活的代码组织</li><li>更好的类型推导</li></ul><h3>setup 函数</h3><p><code>setup()</code> 是组合式 API 的入口点。它在组件创建之前执行，一旦 props 被解析，就将作为组合式 API 的入口。</p><pre><code>export default {\n  setup(props, context) {\n    // 在这里声明响应式状态、计算属性、方法等\n    return {}\n  }\n}</code></pre><h3>响应式基础</h3><p>Vue 3 提供了 <code>ref()</code> 和 <code>reactive()</code> 两种方式来创建响应式数据。</p><h3>计算属性与侦听器</h3><p>使用 <code>computed()</code> 创建计算属性，使用 <code>watch()</code> 和 <code>watchEffect()</code> 创建侦听器。</p><p>组合式 API 为大型应用提供了更好的可维护性和代码组织方式。</p>",
			"cover":        "https://picsum.photos/seed/vue3/800/400",
			"category_id":  frontendID,
			"tags":         []string{"Vue.js", "TypeScript"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       true,
			"created_at":   now.Add(-20 * 24 * time.Hour),
			"updated_at":   now.Add(-2 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f202"),
			"title":     "使用 Go 构建高性能 RESTful API",
			"slug":      "go-restful-api",
			"summary":   "从零开始使用 Go 语言和 Gin 框架构建一个高性能的 RESTful API 服务，涵盖路由、中间件、数据库操作等核心内容。",
			"content_md": articleGoAPI(),
			"content_html": "<h2>项目初始化</h2><p>使用 Go 构建现代 Web API 是一个非常高效的选择。Go 的并发模型和编译速度使其成为后端开发的理想语言。</p><h3>Gin 框架入门</h3><p>Gin 是 Go 中最流行的 Web 框架之一，以高性能和简洁的 API 著称。</p><pre><code>r := gin.Default()\nr.GET(\"/api/posts\", getPosts)\nr.Run(\":8080\")</code></pre><h3>中间件设计</h3><p>中间件是 Gin 框架的核心概念，可以用于日志记录、认证、CORS 处理等。</p><h3>数据库集成</h3><p>本文使用 MongoDB 作为数据库，通过官方驱动进行连接和操作。</p><h3>错误处理</h3><p>统一的错误处理机制是生产级 API 的必备要素。</p><p>Go + Gin 的组合能够轻松构建出高性能、易维护的 API 服务。</p>",
			"cover":        "https://picsum.photos/seed/goapi/800/400",
			"category_id":  backendID,
			"tags":         []string{"Go", "MongoDB"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-18 * 24 * time.Hour),
			"updated_at":   now.Add(-3 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f203"),
			"title":     "TypeScript 高级类型体操详解",
			"slug":      "typescript-advanced-types",
			"summary":   "掌握 TypeScript 的高级类型系统：条件类型、映射类型、模板字面量类型，让你的代码更加类型安全。",
			"content_md": articleTSAdvanced(),
			"content_html": "<h2>条件类型</h2><p>条件类型允许我们根据类型条件来选择不同的类型结果，类似于类型层面的三元表达式。</p><pre><code>type IsString&lt;T&gt; = T extends string ? true : false</code></pre><h2>映射类型</h2><p>映射类型可以基于已有类型创建新的类型，非常适用于类型转换。</p><h2>模板字面量类型</h2><p>TypeScript 4.1 引入的模板字面量类型，让我们可以在类型层面操作字符串。</p><p>掌握高级类型是成为 TypeScript 高手的必经之路。</p>",
			"cover":        "https://picsum.photos/seed/typescript/800/400",
			"category_id":  frontendID,
			"tags":         []string{"TypeScript", "前端开发"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-15 * 24 * time.Hour),
			"updated_at":   now.Add(-5 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f204"),
			"title":     "Docker 容器化部署最佳实践",
			"slug":      "docker-deployment-best-practices",
			"summary":   "从 Dockerfile 编写到多阶段构建、镜像优化、Docker Compose 编排，全面掌握容器化部署的核心技巧。",
			"content_md": articleDocker(),
			"content_html": "<h2>Dockerfile 最佳实践</h2><p>编写高质量的 Dockerfile 是容器化的第一步。</p><h3>多阶段构建</h3><p>多阶段构建可以显著减小最终镜像体积。</p><pre><code>FROM golang:1.21 AS builder\nWORKDIR /app\nCOPY . .\nRUN go build -o server\n\nFROM alpine:latest\nCOPY --from=builder /app/server /server\nCMD [\"/server\"]</code></pre><h3>Docker Compose</h3><p>使用 Docker Compose 可以方便地编排多个容器。</p><h2>安全建议</h2><ul><li>使用非 root 用户运行应用</li><li>定期更新基础镜像</li><li>使用 .dockerignore 排除不必要文件</li></ul>",
			"cover":        "https://picsum.photos/seed/docker/800/400",
			"category_id":  devopsID,
			"tags":         []string{"Docker", "DevOps"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-12 * 24 * time.Hour),
			"updated_at":   now.Add(-1 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f205"),
			"title":     "React Hooks 深度解析",
			"slug":      "react-hooks-deep-dive",
			"summary":   "深入理解 React Hooks 的工作原理、常见陷阱和性能优化策略，帮助你写出更高质量的 React 代码。",
			"content_md": articleReactHooks(),
			"content_html": "<h2>Hooks 的本质</h2><p>React Hooks 允许你在函数组件中使用状态和副作用，是 React 16.8 引入的革命性特性。</p><h2>useState 与 useReducer</h2><p>对于简单状态使用 <code>useState</code>，复杂状态逻辑推荐 <code>useReducer</code>。</p><h2>useEffect 陷阱</h2><p>useEffect 的依赖数组是最容易出错的地方，需要仔细管理。</p><h2>自定义 Hooks</h2><p>自定义 Hooks 是复用有状态逻辑的最佳方式。</p><pre><code>function useWindowSize() {\n  const [size, setSize] = useState({ width: 0, height: 0 })\n  useEffect(() => {\n    const handler = () => setSize({ width: window.innerWidth, height: window.innerHeight })\n    handler()\n    window.addEventListener('resize', handler)\n    return () => window.removeEventListener('resize', handler)\n  }, [])\n  return size\n}</code></pre>",
			"cover":        "https://picsum.photos/seed/react/800/400",
			"category_id":  frontendID,
			"tags":         []string{"React", "TypeScript"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-10 * 24 * time.Hour),
			"updated_at":   now.Add(-2 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f206"),
			"title":     "MongoDB 聚合管道实战",
			"slug":      "mongodb-aggregation-pipeline",
			"summary":   "通过实际案例深入学习 MongoDB 聚合框架，掌握 $match、$group、$lookup 等核心操作符的用法。",
			"content_md": articleMongoAggregation(),
			"content_html": "<h2>聚合管道简介</h2><p>MongoDB 聚合管道（Aggregation Pipeline）是数据处理的神器，类似于 Linux 的管道命令。</p><h3>$match 和 $group</h3><p>最基本的聚合操作是先过滤再分组。</p><pre><code>db.orders.aggregate([\n  { $match: { status: \"completed\" } },\n  { $group: { _id: \"$customerId\", total: { $sum: \"$amount\" } } }\n])</code></pre><h3>$lookup 联表查询</h3><p>MongoDB 的 $lookup 相当于 SQL 的 LEFT JOIN。</p><h3>$unwind 展开数组</h3><p>当文档中包含数组字段时，$unwind 可以将其展开为多个文档。</p><p>聚合管道是 MongoDB 最强大的功能之一。</p>",
			"cover":        "https://picsum.photos/seed/mongodb/800/400",
			"category_id":  backendID,
			"tags":         []string{"MongoDB", "Go"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-8 * 24 * time.Hour),
			"updated_at":   now.Add(-4 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f207"),
			"title":     "CSS Grid 与 Flexbox 布局终极对比",
			"slug":      "css-grid-vs-flexbox",
			"summary":   "什么时候用 Grid？什么时候用 Flexbox？通过实际场景对比，彻底搞懂两种布局方式的使用时机。",
			"content_md": articleCSSLayout(),
			"content_html": "<h2>核心区别</h2><p>Flexbox 是一维布局，Grid 是二维布局。这是最根本的区别。</p><h2>Flexbox 适用场景</h2><ul><li>导航栏</li><li>卡片列表</li><li>表单布局</li></ul><h2>Grid 适用场景</h2><ul><li>整体页面布局</li><li>复杂的仪表盘</li><li>图片画廊</li></ul><h2>实战对比</h2><p>通过构建一个博客首页布局，同时使用 Grid 和 Flexbox 两种方案，直观感受差异。</p><p>两者不是互斥的，实际项目中常常混合使用。</p>",
			"cover":        "https://picsum.photos/seed/csslayout/800/400",
			"category_id":  frontendID,
			"tags":         []string{"CSS", "性能优化"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-6 * 24 * time.Hour),
			"updated_at":   now.Add(-1 * 24 * time.Hour),
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f208"),
			"title":     "Kubernetes 入门：从 Pod 到 Service",
			"slug":      "kubernetes-introduction",
			"summary":   "零基础入门 Kubernetes，理解 Pod、Deployment、Service 等核心概念，快速搭建你的第一个 K8s 集群。",
			"content_md": articleK8s(),
			"content_html": "<h2>什么是 Kubernetes</h2><p>Kubernetes（K8s）是一个开源的容器编排平台，用于自动化部署、扩展和管理容器化应用。</p><h2>核心概念</h2><h3>Pod</h3><p>Pod 是 Kubernetes 中最小的部署单元，包含一个或多个容器。</p><h3>Deployment</h3><p>Deployment 管理无状态应用，确保指定数量的 Pod 副本持续运行。</p><h3>Service</h3><p>Service 为一组 Pod 提供稳定的网络端点。</p><pre><code>apiVersion: v1\nkind: Service\nmetadata:\n  name: my-service\nspec:\n  selector:\n    app: my-app\n  ports:\n    - port: 80\n      targetPort: 8080</code></pre>",
			"cover":        "https://picsum.photos/seed/k8s/800/400",
			"category_id":  devopsID,
			"tags":         []string{"Docker", "DevOps"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-5 * 24 * time.Hour),
			"updated_at":   now,
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f209"),
			"title":     "程序员的 2024 年度回顾",
			"slug":      "2024-year-in-review",
			"summary":   "回顾过去一年的技术成长、开源贡献和生活感悟，展望新一年的技术方向和个人目标。",
			"content_md": articleYearReview(),
			"content_html": "<h2>技术成长</h2><p>这一年深入学习了 Go 语言和云原生技术，参与了多个开源项目。</p><h2>开源贡献</h2><p>在 GitHub 上贡献了 200+ commits，维护了 3 个开源项目。</p><h2>生活感悟</h2><p>保持学习和生活的平衡很重要。今年养成了每周跑步的习惯，身体状况好了很多。</p><h2>新年展望</h2><ul><li>深入学习 Rust</li><li>参与更多开源社区活动</li><li>坚持技术写作</li></ul>",
			"cover":        "https://picsum.photos/seed/yearreview/800/400",
			"category_id":  lifeID,
			"tags":         []string{},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(2),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-3 * 24 * time.Hour),
			"updated_at":   now,
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f20a"),
			"title":     "Go 语言并发编程：goroutine 与 channel",
			"slug":      "go-concurrency-goroutine-channel",
			"summary":   "深入理解 Go 的并发模型，掌握 goroutine、channel、select 和 sync 包的使用，写出高效的并发程序。",
			"content_md": articleGoConcurrency(),
			"content_html": "<h2>Goroutine</h2><p>Goroutine 是 Go 中的轻量级线程，创建成本极低。</p><pre><code>go func() {\n    fmt.Println(\"Hello from goroutine\")\n}()</code></pre><h2>Channel</h2><p>Channel 是 goroutine 之间通信的管道。</p><pre><code>ch := make(chan string)\ngo func() { ch <- \"hello\" }()\nmsg := <-ch</code></pre><h2>Select</h2><p>Select 语句可以同时等待多个 channel 操作。</p><h2>sync 包</h2><p>对于传统的锁机制，Go 提供了 <code>sync.Mutex</code> 和 <code>sync.WaitGroup</code>。</p><p>Go 的并发模型是 \"不要通过共享内存来通信，而要通过通信来共享内存\"。</p>",
			"cover":        "https://picsum.photos/seed/goconcurrency/800/400",
			"category_id":  backendID,
			"tags":         []string{"Go", "性能优化"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-2 * 24 * time.Hour),
			"updated_at":   now,
		},
		// ---- Draft articles ----
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f20b"),
			"title":     "WebAssembly 入门教程（草稿）",
			"slug":      "webassembly-getting-started",
			"summary":   "WebAssembly 是 Web 的未来，本文将带你从零开始了解这项技术。",
			"content_md": "# WebAssembly 入门\n\n这是一篇草稿文章，正在编写中...",
			"content_html": "<h2>WebAssembly 入门</h2><p>这是一篇草稿文章，正在编写中...</p>",
			"cover":        "",
			"category_id":  frontendID,
			"tags":         []string{"Vue.js", "性能优化"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "draft",
			"is_top":       false,
			"created_at":   now.Add(-1 * 24 * time.Hour),
			"updated_at":   now,
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f20c"),
			"title":     "Node.js 微服务架构设计（草稿）",
			"slug":      "nodejs-microservice-architecture",
			"summary":   "探讨如何使用 Node.js 构建可扩展的微服务架构，包括服务发现、负载均衡和链路追踪。",
			"content_md": "# Node.js 微服务\n\n草稿内容，待完善...",
			"content_html": "<h2>Node.js 微服务</h2><p>草稿内容，待完善...</p>",
			"cover":        "",
			"category_id":  backendID,
			"tags":         []string{"Node.js"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "draft",
			"is_top":       false,
			"created_at":   now.Add(-12 * time.Hour),
			"updated_at":   now,
		},
		// ---- Scheduled article ----
		{
			"_id":        mustParseID("60d5ec49f1b2c3a1b4e5f20d"),
			"title":      "2025 前端技术趋势预测",
			"slug":       "2025-frontend-trends",
			"summary":    "展望 2025 年前端技术发展方向：Server Components、AI 辅助开发、边缘计算等。",
			"content_md": "# 2025 前端趋势\n\n这是一篇定时发布的文章...",
			"content_html": "<h2>2025 前端趋势</h2><p>这是一篇定时发布的文章...</p>",
			"cover":        "https://picsum.photos/seed/trends2025/800/400",
			"category_id":  frontendID,
			"tags":         []string{"Vue.js", "React"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "scheduled",
			"is_top":       false,
			"publish_at":   &futureTime,
			"created_at":   now,
			"updated_at":   now,
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f20e"),
			"title":     "开源博客系统 gulu-blog-pro 开发纪实",
			"slug":      "gulu-blog-pro-development",
			"summary":   "分享开发 gulu-blog-pro 博客系统的全过程，从技术选型到架构设计，再到功能实现。",
			"content_md": articleOpenSource(),
			"content_html": "<h2>项目背景</h2><p>作为一个程序员，拥有自己的博客是一件很酷的事情。市面上的博客系统要么太重，要么功能不够，于是决定自己动手。</p><h2>技术选型</h2><ul><li>前端：Vue 3 + TypeScript</li><li>后端：Go + Gin</li><li>数据库：MongoDB</li><li>缓存：Redis</li></ul><h2>架构设计</h2><p>采用前后端分离架构，RESTful API 风格，JWT 认证。</p><h2>功能特性</h2><p>文章管理、分类标签、评论系统、数据统计、SEO 优化等。</p>",
			"cover":        "https://picsum.photos/seed/gulublog/800/400",
			"category_id":  opensourceID,
			"tags":         []string{"Go", "Vue.js", "开源"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-4 * 24 * time.Hour),
			"updated_at":   now,
		},
		{
			"_id":       mustParseID("60d5ec49f1b2c3a1b4e5f20f"),
			"title":     "从零搭建 Vue 3 组件库",
			"slug":      "build-vue3-component-library",
			"summary":   "手把手教你搭建一个 Vue 3 组件库，包含开发环境搭建、组件设计、文档生成和 npm 发布的完整流程。",
			"content_md": articleVue3Lib(),
			"content_html": "<h2>环境搭建</h2><p>使用 Vite + Vue 3 + TypeScript 作为组件库的开发基础。</p><h2>组件设计原则</h2><ul><li>单一职责</li><li>可组合性</li><li>无障碍访问</li></ul><h2>打包发布</h2><p>使用 Rollup 进行打包，发布到 npm 仓库。</p><p>构建组件库是对前端工程化能力的综合锻炼。</p>",
			"cover":        "https://picsum.photos/seed/vue3lib/800/400",
			"category_id":  opensourceID,
			"tags":         []string{"Vue.js", "TypeScript", "开源"},
			"views":        int64(0),
			"likes":        int64(0),
			"comment_count": int64(0),
			"status":       "published",
			"is_top":       false,
			"created_at":   now.Add(-7 * 24 * time.Hour),
			"updated_at":   now.Add(-1 * 24 * time.Hour),
		},
	}

	coll := db.Collection("articles")
	docs := make([]interface{}, len(articles))
	for i, a := range articles {
		docs[i] = a
	}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed articles")
	}

	published := 0
	draft := 0
	scheduled := 0
	for _, a := range articles {
		switch a["status"] {
		case "published":
			published++
		case "draft":
			draft++
		case "scheduled":
			scheduled++
		}
	}
	log.Info().Int("published", published).Int("draft", draft).Int("scheduled", scheduled).Msg("Articles seeded")

	ids := make(map[string]primitive.ObjectID)
	for _, a := range articles {
		ids[a["slug"].(string)] = a["_id"].(primitive.ObjectID)
	}
	return ids
}

// ---------- Comments ----------

func seedComments(ctx context.Context, db *mongo.Database, articleIDs map[string]primitive.ObjectID) {
	now := time.Now()

	articleVue3 := articleIDs["vue3-composition-api-guide"]
	articleGo := articleIDs["go-restful-api"]
	articleTS := articleIDs["typescript-advanced-types"]
	articleDocker := articleIDs["docker-deployment-best-practices"]
	articleReact := articleIDs["react-hooks-deep-dive"]
	articleK8s := articleIDs["kubernetes-introduction"]
	articleYear := articleIDs["2024-year-in-review"]
	articleGoCon := articleIDs["go-concurrency-goroutine-channel"]
	articleOS := articleIDs["gulu-blog-pro-development"]

	comments := []bson.M{
		// Vue3 article comments
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f301"),
			"article_id":  articleVue3,
			"nickname":    "小明同学",
			"email":       "xiaoming@example.com",
			"content":     "写得太好了！终于把组合式 API 搞明白了，特别是 setup 语法糖那部分，之前一直不太理解。",
			"status":      "approved",
			"created_at":  now.Add(-19 * 24 * time.Hour),
		},
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f302"),
			"article_id":  articleVue3,
			"nickname":    "前端小白",
			"email":       "frontend@example.com",
			"content":     "请问 ref 和 reactive 在实际项目中应该优先使用哪个呢？",
			"status":      "approved",
			"created_at":  now.Add(-18 * 24 * time.Hour),
		},
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f303"),
			"article_id":  articleVue3,
			"nickname":    "码农老王",
			"email":       "wang@example.com",
			"content":     "回复楼上：官方推荐优先使用 ref，因为它对基本类型和对象都适用，而且解构后不会丢失响应性。",
			"status":      "approved",
			"reply_to":    mustParseObjectID("60d5ec49f1b2c3a1b4e5f302"),
			"created_at":  now.Add(-17 * 24 * time.Hour),
		},
		// Go API article comments
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f304"),
			"article_id":  articleGo,
			"nickname":    "Gopher",
			"email":       "gopher@example.com",
			"content":     "Go + Gin 确实是非常高效的组合，我们团队也用的这个技术栈。中间件那部分写得很好！",
			"status":      "approved",
			"created_at":  now.Add(-17 * 24 * time.Hour),
		},
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f305"),
			"article_id":  articleGo,
			"nickname":    "路人甲",
			"email":       "passerby@example.com",
			"content":     "想问下如何优雅地处理 MongoDB 的事务？",
			"status":      "pending",
			"created_at":  now.Add(-10 * time.Hour),
		},
		// TypeScript article comment
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f306"),
			"article_id":  articleTS,
			"nickname":    "类型体操选手",
			"email":       "types@example.com",
			"content":     "条件类型那一节讲得很透彻！希望能出一期 infer 关键字的专题。",
			"status":      "approved",
			"created_at":  now.Add(-14 * 24 * time.Hour),
		},
		// Docker article comments
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f307"),
			"article_id":  articleDocker,
			"nickname":    "运维小哥",
			"email":       "devops@example.com",
			"content":     "多阶段构建那部分帮了我大忙，镜像从 1.2G 缩减到了 120M，太赞了！",
			"status":      "approved",
			"created_at":  now.Add(-11 * 24 * time.Hour),
		},
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f308"),
			"article_id":  articleDocker,
			"nickname":    "新手运维",
			"email":       "newbie@example.com",
			"content":     "请问 docker-compose 里怎么配置健康检查？",
			"status":      "approved",
			"admin_reply": "可以使用 healthcheck 指令，例如：healthcheck:\n  test: [\"CMD\", \"curl\", \"-f\", \"http://localhost:8080/health\"]\n  interval: 30s\n  timeout: 10s\n  retries: 3",
			"created_at":  now.Add(-10 * 24 * time.Hour),
		},
		// React article comment
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f309"),
			"article_id":  articleReact,
			"nickname":    "React 爱好者",
			"email":       "reactfan@example.com",
			"content":     "自定义 Hooks 那个 useWindowSize 的例子很实用，已收藏！",
			"status":      "approved",
			"created_at":  now.Add(-9 * 24 * time.Hour),
		},
		// K8s article comment
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f30a"),
			"article_id":  articleK8s,
			"nickname":    "云原生新手",
			"email":       "cloud@example.com",
			"content":     "写得通俗易懂，终于搞懂了 Pod 和 Deployment 的关系！期待出 Ingress 的教程。",
			"status":      "approved",
			"created_at":  now.Add(-4 * 24 * time.Hour),
		},
		// Year review comments
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f30b"),
			"article_id":  articleYear,
			"nickname":    "同行",
			"email":       "peer@example.com",
			"content":     "同感！技术成长和生活平衡确实很重要。跑步我也是今年开始坚持的，一起加油！",
			"status":      "approved",
			"created_at":  now.Add(-2 * 24 * time.Hour),
		},
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f30c"),
			"article_id":  articleYear,
			"nickname":    "广告机器人",
			"email":       "spam@spam.com",
			"content":     "这是一条垃圾评论，用于测试评论过滤功能。",
			"status":      "rejected",
			"created_at":  now.Add(-1 * 24 * time.Hour),
		},
		// Go concurrency comment
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f30d"),
			"article_id":  articleGoCon,
			"nickname":    "Go 新手",
			"email":       "gonewbie@example.com",
			"content":     "channel 的方向性（只读/只写）之前一直没搞明白，看了这篇文章终于理解了。",
			"status":      "approved",
			"created_at":  now.Add(-1 * 24 * time.Hour),
		},
		// Open source article comment
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f30e"),
			"article_id":  articleOS,
			"nickname":    "开源爱好者",
			"email":       "ossfan@example.com",
			"content":     "支持开源！这个博客系统看起来不错，准备 star 一下。",
			"status":      "approved",
			"created_at":  now.Add(-3 * 24 * time.Hour),
		},
		// A pending comment for testing moderation
		{
			"_id":         mustParseID("60d5ec49f1b2c3a1b4e5f30f"),
			"article_id":  articleVue3,
			"nickname":    "测试用户",
			"email":       "test@example.com",
			"content":     "这是一条待审核的评论，用于测试评论管理功能。",
			"status":      "pending",
			"created_at":  now.Add(-30 * time.Minute),
		},
	}

	coll := db.Collection("comments")
	docs := make([]interface{}, len(comments))
	for i, c := range comments {
		docs[i] = c
	}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed comments")
	}

	approved := 0
	pending := 0
	rejected := 0
	for _, c := range comments {
		switch c["status"] {
		case "approved":
			approved++
		case "pending":
			pending++
		case "rejected":
			rejected++
		}
	}
	log.Info().Int("approved", approved).Int("pending", pending).Int("rejected", rejected).Msg("Comments seeded")
}

// ---------- Site Config ----------

func seedSiteConfig(ctx context.Context, db *mongo.Database) {
	now := time.Now()
	socialLinks := `{"github":"https://github.com/yourusername","twitter":"https://twitter.com/yourusername","email":"gulu@example.com"}`
	friendLinks := `[{"name":"阮一峰的博客","url":"https://www.ruanyifeng.com/blog/"},{"name":"张鑫旭的博客","url":"https://www.zhangxinxu.com/"},{"name":"冴羽的博客","url":"https://github.com/mqyqingfeng/Blog"}]`

	configs := []bson.M{
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f401"), "key": "site_name", "value": "咕噜博客", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f402"), "key": "site_description", "value": "一个关于前端、后端、DevOps 和开源技术的个人博客", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f403"), "key": "site_keywords", "value": "博客,前端,后端,Go,Vue,TypeScript,Docker,Kubernetes", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f404"), "key": "site_url", "value": "http://localhost:5173", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f405"), "key": "logo", "value": "", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f406"), "key": "favicon", "value": "/favicon.ico", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f407"), "key": "author_name", "value": "咕噜", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f408"), "key": "author_avatar", "value": "https://picsum.photos/seed/avatar/200/200", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f409"), "key": "author_bio", "value": "全栈开发者，热爱开源，专注前端与云原生技术。记录技术与生活的点滴。", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f40a"), "key": "social_links", "value": socialLinks, "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f40b"), "key": "footer_text", "value": "© 2024 咕噜博客. All rights reserved. Powered by gulu-blog-pro", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f40c"), "key": "friend_links", "value": friendLinks, "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f40d"), "key": "about_content", "value": `## 关于我

你好！我是**咕噜**，一名全栈开发者，热爱开源，专注于前端与云原生技术。

## 技术栈

- **前端**：Vue 3、TypeScript、Tailwind CSS
- **后端**：Go、Gin、MongoDB
- **DevOps**：Docker、Kubernetes、GitHub Actions

## 联系方式

- GitHub: [github.com/yourusername](https://github.com/yourusername)
- Email: gulu@example.com

---

> 写代码是一种创造，写博客是一种分享。`, "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f40e"), "key": "icp_number", "value": "", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f40f"), "key": "icp_link", "value": "", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f410"), "key": "icp_visible", "value": "false", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f411"), "key": "comment_enabled", "value": "false", "updated_at": now},
		{"_id": mustParseID("60d5ec49f1b2c3a1b4e5f412"), "key": "comment_review", "value": "true", "updated_at": now},
	}

	coll := db.Collection("site_config")
	docs := make([]interface{}, len(configs))
	for i, c := range configs {
		docs[i] = c
	}
	if _, err := coll.InsertMany(ctx, docs); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed site config")
	}
	log.Info().Int("count", len(configs)).Msg("Site config seeded")
}

// ---------- Nav Menus ----------

func seedNavMenus(ctx context.Context, db *mongo.Database) {
	if err := database.SeedNavMenus(ctx, db); err != nil {
		log.Fatal().Err(err).Msg("Failed to seed nav menus")
	}
}

// ---------- Helpers ----------

func mustParseID(hex string) primitive.ObjectID {
	id, err := primitive.ObjectIDFromHex(hex)
	if err != nil {
		log.Fatal().Str("hex", hex).Err(err).Msg("Invalid ObjectID hex")
	}
	return id
}

func mustParseObjectID(hex string) *primitive.ObjectID {
	id, err := primitive.ObjectIDFromHex(hex)
	if err != nil {
		log.Fatal().Str("hex", hex).Err(err).Msg("Invalid ObjectID hex")
	}
	return &id
}

// ---------- Article content (Markdown) ----------

func articleVue3CompositionAPI() string {
	mermaidBlock := ":::mermaid\ngraph TD\n    A[创建组件实例] --> B[解析 Props]\n    B --> C[调用 setup 函数]\n    C --> D{组合式 API 初始化}\n    D --> E[ref / reactive 创建响应式数据]\n    D --> F[computed 创建计算属性]\n    D --> G[watch / watchEffect 注册侦听器]\n    D --> H[onMounted 注册生命周期]\n    E --> I[组件挂载到 DOM]\n    F --> I\n    G --> I\n    H --> I\n    I --> J[组件更新 diff/patch]\n    J --> K[组件卸载 onUnmounted]\n:::"
	tipBlock := ":::tip\n如果你正在开发一个大型项目，强烈建议使用组合式 API + script setup 语法糖，体验会好很多。\n:::"
	warningBlock := ":::warning\nreactive() 解构后会丢失响应性，需要用 toRefs() 保持。这是一个常见的陷阱！\n:::"
	infoBlock := ":::info\n组合函数以 use 开头是一种约定，方便识别和自动导入。\n:::"
	codeBlock1 := "```vue\n<!-- 传统写法 -->\n<script>\nexport default {\n  setup(props, context) {\n    const count = ref(0)\n    const doubled = computed(() => count.value * 2)\n    function increment() { count.value++ }\n    onMounted(() => { console.log('mounted!') })\n    return { count, doubled, increment }\n  }\n}\n</script>\n\n<!-- 推荐写法：script setup 语法糖 -->\n<script setup>\nconst count = ref(0)\nconst doubled = computed(() => count.value * 2)\nfunction increment() { count.value++ }\nonMounted(() => { console.log('mounted!') })\n</script>\n```"
	codeBlock2 := "```typescript\nconst count = ref(0)\nconsole.log(count.value) // 0\ncount.value++\n\n// 也可以包裹对象\nconst user = ref({ name: '咕噜', age: 25 })\nuser.value.name = 'GuLu'\n```"
	codeBlock3 := "```typescript\nconst state = reactive({\n  name: 'Vue',\n  version: 3,\n  features: ['Composition API', 'Teleport', 'Suspense']\n})\n\n// 错误：解构后丢失响应性\nconst { name } = state // name 不是响应式的！\n\n// 正确：使用 toRefs\nconst { name, version } = toRefs(state)\nconsole.log(name.value) // 'Vue'\n```"
	codeBlock4 := "```typescript\n// composables/useCounter.ts\nexport function useCounter(initialValue = 0) {\n  const count = ref(initialValue)\n  const doubled = computed(() => count.value * 2)\n\n  function increment() { count.value++ }\n  function decrement() { count.value-- }\n  function reset() { count.value = initialValue }\n\n  return { count, doubled, increment, decrement, reset }\n}\n\n// 在组件中使用\nconst { count, doubled, increment } = useCounter(10)\n```"

	return "# Vue 3 组合式 API 完全指南\n\n" +
		"## 什么是组合式 API\n\n" +
		"组合式 API（Composition API）是 Vue 3 中引入的一组 API，它允许我们使用函数的方式来组织组件逻辑。相比选项式 API，它提供了更好的代码组织和逻辑复用能力。\n\n" +
		"## 组件生命周期\n\n" +
		mermaidBlock + "\n\n" +
		"## 核心优势\n\n" +
		"| 特性 | 选项式 API | 组合式 API |\n" +
		"|------|-----------|-----------|\n" +
		"| 逻辑组织 | 按选项类型分散 | 按逻辑关注点聚合 |\n" +
		"| 逻辑复用 | Mixins（容易命名冲突） | 组合函数（无冲突） |\n" +
		"| TypeScript | 需要 Class API 辅助 | 原生友好，完整推导 |\n" +
		"| Tree-shaking | 较差（全部注入） | 优秀（按需引入） |\n\n" +
		tipBlock + "\n\n" +
		"## setup 函数与 script setup\n\n" +
		codeBlock1 + "\n\n" +
		"## 响应式基础\n\n" +
		"### ref() — 适合基本类型\n\n" +
		codeBlock2 + "\n\n" +
		"### reactive() — 适合对象\n\n" +
		warningBlock + "\n\n" +
		codeBlock3 + "\n\n" +
		"## 自定义 Composable\n\n" +
		"组合函数是组合式 API 的精华所在：\n\n" +
		codeBlock4 + "\n\n" +
		infoBlock + "\n\n" +
		"## 依赖追踪原理\n\n" +
		"Vue 3 的响应式系统基于 **依赖收集** 和 **派发更新** 两个核心机制。当组件渲染时，effect 会收集用到的响应式依赖；当依赖变化时，触发 trigger 重新执行 effect。\n\n" +
		"核心公式可以表示为：\n\n" +
		"$$\n\\\\text{effect} = f(\\\\text{deps}_1, \\\\text{deps}_2, \\\\ldots, \\\\text{deps}_n)\n$$\n\n" +
		"当 $\\\\text{deps}_i$ 发生变化时，自动重新求值 $\\\\text{effect}$，其中时间复杂度为 $O(1)$ 的依赖查找和 $O(k)$ 的受影响 effect 重新执行（$k$ 为受影响的 effect 数量）。\n\n" +
		"组合式 API 为大型应用提供了更好的可维护性和代码组织方式。"
}

func articleGoAPI() string {
	mermaidSeq := ":::mermaid\nsequenceDiagram\n    participant C as 客户端\n    participant N as Nginx\n    participant G as Gin Server\n    participant M as MongoDB\n    participant R as Redis\n\n    C->>N: HTTP 请求\n    N->>G: 反向代理 /api/*\n    G->>G: 中间件链 (CORS 日志 限流 JWT)\n    alt 需要认证\n        G->>R: 验证 Refresh Token\n        R-->>G: Token 有效\n    end\n    G->>M: 数据库操作\n    M-->>G: 查询结果\n    G->>R: 写入缓存 (TTL=5min)\n    G-->>N: JSON 响应\n    N-->>C: HTTP Response\n:::"
	dangerBlock := ":::danger\n生产环境中，所有数据库查询必须设置超时！未设置超时的查询可能阻塞整个服务。\n:::"
	code1 := "```go\npackage main\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc main() {\n    r := gin.Default()\n\n    // 路由组\n    v1 := r.Group(\"/api/v1\")\n    {\n        v1.GET(\"/articles\", listArticles)\n        v1.GET(\"/articles/:slug\", getArticle)\n        v1.POST(\"/articles\", createArticle)\n    }\n\n    r.Run(\":8080\")\n}\n```"
	code2 := "```go\n// JWT 认证中间件\nfunc AuthMiddleware() gin.HandlerFunc {\n    return func(c *gin.Context) {\n        token := c.GetHeader(\"Authorization\")\n        if token == \"\" {\n            c.JSON(401, gin.H{\"error\": \"unauthorized\"})\n            c.Abort()\n            return\n        }\n        claims, err := parseToken(token)\n        if err != nil {\n            c.JSON(401, gin.H{\"error\": \"invalid token\"})\n            c.Abort()\n            return\n        }\n        c.Set(\"userID\", claims.UserID)\n        c.Set(\"role\", claims.Role)\n        c.Next()\n    }\n}\n```"
	code3 := "```go\nfunc listArticles(c *gin.Context) {\n    page, _ := strconv.Atoi(c.DefaultQuery(\"page\", \"1\"))\n    pageSize, _ := strconv.Atoi(c.DefaultQuery(\"page_size\", \"10\"))\n    skip := (page - 1) * pageSize\n\n    // MongoDB 聚合管道\n    pipeline := bson.A{\n        bson.M{\"$match\": bson.M{\"status\": \"published\"}},\n        bson.M{\"$sort\": bson.M{\"created_at\": -1}},\n        bson.M{\"$skip\": skip},\n        bson.M{\"$limit\": pageSize},\n        bson.M{\"$lookup\": bson.M{\n            \"from\":         \"categories\",\n            \"localField\":   \"category_id\",\n            \"foreignField\": \"_id\",\n            \"as\":           \"category\",\n        }},\n    }\n    cursor, err := collection.Aggregate(ctx, pipeline)\n    // ...\n}\n```"

	return "# 使用 Go 构建高性能 RESTful API\n\n" +
		"## 项目初始化\n\n" +
		"使用 Go 构建现代 Web API 是一个非常高效的选择。Go 的并发模型和编译速度使其成为后端开发的理想语言。\n\n" +
		"## 请求处理流程\n\n" +
		mermaidSeq + "\n\n" +
		"## Gin 框架入门\n\n" +
		code1 + "\n\n" +
		"## 中间件设计\n\n" +
		code2 + "\n\n" +
		"## 分页查询\n\n" +
		code3 + "\n\n" +
		dangerBlock + "\n\n" +
		"## 性能指标\n\n" +
		"API 的响应时间分布满足对数正态分布，其中中位数响应时间为 $\\\\tilde{T} = e^{\\\\mu}$，99 分位约为：\n\n" +
		"$$\nP_{99} \\\\approx \\\\tilde{T} \\cdot e^{2.326 \\\\sigma}\n$$\n\n" +
		"通过缓存热点数据，可将 $\\\\sigma$ 降低约 60%，显著改善尾部延迟。"
}

func articleTSAdvanced() string {
	noteBlock := ":::note\n类型体操（Type Gymnastics）是 TypeScript 社区的黑话，指利用 TS 类型系统的高级特性来完成复杂的类型计算。\n:::"
	code1 := "```typescript\ntype IsString<T> = T extends string ? true : false\n\ntype A = IsString<'hello'> // true\ntype B = IsString<42>      // false\n```"
	code2 := "```typescript\ntype Readonly<T> = {\n  readonly [P in keyof T]: T[P]\n}\n\ntype Optional<T> = {\n  [P in keyof T]?: T[P]\n}\n```"
	code3 := "```typescript\ntype EventName<T extends string> = `on${Capitalize<T>}`\ntype ClickEvent = EventName<'click'> // 'onClick'\n```"
	code4 := "```typescript\n// 提取 Promise 内部类型\ntype UnwrapPromise<T> = T extends Promise<infer U> ? U : T\n\ntype A = UnwrapPromise<Promise<string>>  // string\ntype B = UnwrapPromise<number>          // number\n```"
	code5 := "```typescript\n// 递归深度 Readonly\ntype DeepReadonly<T> = {\n  readonly [P in keyof T]: T[P] extends object\n    ? DeepReadonly<T[P]>\n    : T[P]\n}\n\nconst config = {\n  db: { host: 'localhost', port: 27017 },\n  cache: { ttl: 300 }\n}\n\n// config.db.host = '127.0.0.1' // 编译报错！\n```"

	return "# TypeScript 高级类型体操详解\n\n" +
		"## 条件类型\n\n" +
		"条件类型允许我们根据类型条件来选择不同的类型结果：\n\n" +
		code1 + "\n\n" +
		"## 映射类型\n\n" +
		code2 + "\n\n" +
		"## 模板字面量类型\n\n" +
		"TypeScript 4.1 引入的模板字面量类型：\n\n" +
		code3 + "\n\n" +
		"## infer 关键字\n\n" +
		noteBlock + "\n\n" +
		code4 + "\n\n" +
		"## 递归条件类型\n\n" +
		"TypeScript 4.5 支持递归条件类型，可以实现深度类型转换：\n\n" +
		code5 + "\n\n" +
		"## 类型空间中的数学\n\n" +
		"从数学角度理解，TypeScript 的类型系统构成一个**格（Lattice）**，其中子类型关系 $\\sqsubseteq$ 定义了偏序。联合类型 $A \\cup B$ 的上确界为 $A \\lor B$，交叉类型 $A \\cap B$ 的下确界为 $A \\land B$。\n\n" +
		"条件类型的分布式律可以表示为：\n\n" +
		"$$\n(A \\lor B) \\text{ extends } U ? X : Y \\;\\equiv\\; (A \\text{ extends } U ? X : Y) \\lor (B \\text{ extends } U ? X : Y)\n$$\n\n" +
		"掌握高级类型是成为 TypeScript 高手的必经之路。"
}

func articleDocker() string {
	mermaidFlow := ":::mermaid\ngraph LR\n    subgraph 构建阶段\n        A[源代码] --> B[Go Builder 镜像]\n        B --> C[编译二进制]\n        C --> D[Alpine 运行镜像]\n    end\n    subgraph 编排阶段\n        D --> E[Docker Compose]\n        E --> F[App Container]\n        E --> G[MongoDB]\n        E --> H[Redis]\n        F --> I[Nginx 反向代理]\n    end\n    I --> J[用户访问 :80]\n:::"
	tipBlock := ":::tip\n使用多阶段构建可以将镜像从 1.2GB 缩减到 ~20MB，效果非常显著！\n:::"
	code1 := "```dockerfile\nFROM golang:1.21 AS builder\nWORKDIR /app\nCOPY go.mod go.sum ./\nRUN go mod download\nCOPY . .\nRUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server\n\nFROM alpine:latest\nRUN apk --no-cache add ca-certificates tzdata\nWORKDIR /app\nCOPY --from=builder /app/server .\nCOPY --from=builder /app/.env .\nEXPOSE 8080\nCMD [\"./server\"]\n```"
	code2 := "```yaml\nversion: '3.8'\nservices:\n  app:\n    build: .\n    environment:\n      - GIN_MODE=release\n    depends_on:\n      mongo:\n        condition: service_started\n      redis:\n        condition: service_started\n  mongo:\n    image: mongo:7\n    volumes:\n      - mongo_data:/data/db\n  redis:\n    image: redis:7-alpine\n    command: redis-server --requirepass secret\nvolumes:\n  mongo_data:\n```"

	return "# Docker 容器化部署最佳实践\n\n" +
		"## 整体架构\n\n" +
		mermaidFlow + "\n\n" +
		"## 多阶段构建\n\n" +
		code1 + "\n\n" +
		tipBlock + "\n\n" +
		"## Docker Compose 编排\n\n" +
		code2 + "\n\n" +
		"## 镜像大小对比\n\n" +
		"| 构建方式 | 基础镜像 | 最终大小 | 缩减比例 |\n" +
		"|---------|---------|---------|--------|\n" +
		"| 单阶段 | golang:1.21 | 1.2 GB | 基准 |\n" +
		"| 多阶段 + alpine | golang:1.21 + alpine | ~120 MB | 90% |\n" +
		"| 多阶段 + scratch | golang:1.21 + scratch | ~8 MB | 99.3% |\n" +
		"| 多阶段 + distroless | golang:1.21 + distroless | ~20 MB | 98.3% |\n\n" +
		"## 安全建议\n\n" +
		"- [x] 使用非 root 用户运行应用\n" +
		"- [x] 定期更新基础镜像\n" +
		"- [x] 使用 .dockerignore 排除不必要文件\n" +
		"- [ ] 启用 content trust 镜像签名验证\n" +
		"- [ ] 配置镜像扫描（Trivy/Snyk）"
}

func articleReactHooks() string {
	tipBlock := ":::tip\n自定义 Hooks 是 React 中复用有状态逻辑的最佳方式，比 Render Props 和 HOC 更简洁直观。\n:::"
	code1 := "```typescript\n// useState：适合简单独立的值\nconst [count, setCount] = useState(0)\n\n// useReducer：适合复杂状态逻辑\ntype State = { count: number; step: number }\ntype Action =\n  | { type: 'increment' }\n  | { type: 'decrement' }\n  | { type: 'setStep'; payload: number }\n\nfunction reducer(state: State, action: Action): State {\n  switch (action.type) {\n    case 'increment':\n      return { ...state, count: state.count + state.step }\n    case 'decrement':\n      return { ...state, count: state.count - state.step }\n    case 'setStep':\n      return { ...state, step: action.payload }\n  }\n}\n\nconst [state, dispatch] = useReducer(reducer, { count: 0, step: 1 })\n```"
	code2 := "```typescript\nfunction useDebounce<T>(value: T, delay: number): T {\n  const [debouncedValue, setDebouncedValue] = useState(value)\n\n  useEffect(() => {\n    const timer = setTimeout(() => setDebouncedValue(value), delay)\n    return () => clearTimeout(timer)\n  }, [value, delay])\n\n  return debouncedValue\n}\n\n// 使用\nconst searchQuery = useDebounce(inputValue, 300)\n```"
	code3 := "```typescript\n// 自定义 Hook：获取窗口尺寸\nfunction useWindowSize() {\n  const [size, setSize] = useState({ width: 0, height: 0 })\n\n  useEffect(() => {\n    const handler = () => setSize({\n      width: window.innerWidth,\n      height: window.innerHeight\n    })\n    handler()\n    window.addEventListener('resize', handler)\n    return () => window.removeEventListener('resize', handler)\n  }, [])\n\n  return size\n}\n```"

	return "# React Hooks 深度解析\n\n" +
		"## Hooks 的本质\n\n" +
		"React Hooks 允许你在函数组件中使用状态和副作用，是 React 16.8 引入的革命性特性。Hooks 底层基于**链表结构**存储在 Fiber 节点上——这就是为什么 Hooks 不能在条件语句中使用的根本原因。\n\n" +
		"## useState vs useReducer\n\n" +
		code1 + "\n\n" +
		"## useEffect 陷阱\n\n" +
		"useEffect 的依赖数组是最容易出错的地方。依赖项的确定规则可以形式化为：\n\n" +
		"$$\nD(f) = \\{x \\in \\text{Scope}(f) \\mid x \\text{ is reactive and used in } f\\}\n$$\n\n" +
		"即函数 $f$ 的依赖集 $D(f)$ 等于其作用域中所有被使用且值可变的响应式变量集合。遗漏依赖会导致闭包陷阱（stale closure），多余依赖会导致不必要的重渲染。\n\n" +
		"## 自定义 Hooks 实战\n\n" +
		code2 + "\n\n" +
		code3 + "\n\n" +
		tipBlock
}

func articleMongoAggregation() string {
	mermaidPipe := ":::mermaid\ngraph LR\n    A[输入文档] --> B[\"$match 过滤\"]\n    B --> C[\"$group 分组\"]\n    C --> D[\"$sort 排序\"]\n    D --> E[\"$project 投影\"]\n    E --> F[\"$limit 截断\"]\n    F --> G[输出结果]\n:::"
	infoBlock := ":::info\n聚合管道类似于 SQL 中的 SELECT + GROUP BY + JOIN + HAVING，但更加灵活和强大。\n:::"
	code1 := "```javascript\ndb.orders.aggregate([\n  { $match: { status: \"completed\", created_at: { $gte: ISODate('2024-01-01') } } },\n  { $group: {\n      _id: \"$customerId\",\n      total:    { $sum: \"$amount\" },\n      count:    { $sum: 1 },\n      avgAmount: { $avg: \"$amount\" }\n  }},\n  { $sort: { total: -1 } },\n  { $limit: 10 }\n])\n```"
	code2 := "```javascript\ndb.articles.aggregate([\n  {\n    $lookup: {\n      from: \"categories\",\n      localField: \"category_id\",\n      foreignField: \"_id\",\n      as: \"category\"\n    }\n  },\n  { $unwind: \"$category\" },\n  {\n    $group: {\n      _id: \"$category.name\",\n      articles: { $push: \"$title\" },\n      totalViews: { $sum: \"$views\" }\n    }\n  }\n])\n```"
	code3 := "```javascript\n// 使用 $facet 同时执行多个聚合管道\ndb.articles.aggregate([\n  {\n    $facet: {\n      metadata: [{ $count: \"total\" }],\n      data: [\n        { $sort: { created_at: -1 } },\n        { $skip: 0 },\n        { $limit: 10 },\n        { $lookup: { from: \"categories\", localField: \"category_id\", foreignField: \"_id\", as: \"category\" } }\n      ]\n    }\n  }\n])\n```"

	return "# MongoDB 聚合管道实战\n\n" +
		"## 管道概览\n\n" +
		mermaidPipe + "\n\n" +
		"## 基本用法\n\n" +
		infoBlock + "\n\n" +
		code1 + "\n\n" +
		"## $lookup 联表查询\n\n" +
		code2 + "\n\n" +
		"## $facet 多面聚合\n\n" +
		"使用 $facet 可以在一次查询中同时获取分页数据和总数，避免两次查询：\n\n" +
		code3 + "\n\n" +
		"## 性能优化公式\n\n" +
		"对于聚合管道，中间结果集大小 $S_n$ 与管道深度 $n$ 的关系满足：\n\n" +
		"$$\nS_n = S_0 \\cdot \\prod_{i=1}^{n} f_i\n$$\n\n" +
		"其中 $f_i \\in [0, 1]$ 是第 $i$ 步的过滤因子。**尽早使用 $match 减小 $S_0$** 是最关键的优化手段——每提前一个 $match$ 步骤，后续所有步骤的运算量都会成比例下降。\n\n" +
		"聚合管道是 MongoDB 最强大的功能之一。"
}

func articleCSSLayout() string {
	tipBlock := ":::tip\nFlexbox 和 Grid 不是互斥的！实际项目中常常混合使用——Grid 管大局，Flexbox 管局部。\n:::"
	code1 := "```css\n/* Flexbox：导航栏布局 */\n.navbar {\n  display: flex;\n  justify-content: space-between;\n  align-items: center;\n  padding: 0 2rem;\n  height: 64px;\n}\n\n/* Grid：页面整体布局 */\n.page-layout {\n  display: grid;\n  grid-template-columns: 240px 1fr 300px;\n  grid-template-rows: 64px 1fr auto;\n  grid-template-areas:\n    'header header  header'\n    'sidebar main aside'\n    'footer footer  footer';\n  min-height: 100vh;\n}\n```"
	code2 := "```css\n/* Grid 子网格 */\n.card-grid {\n  display: grid;\n  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));\n  gap: 1.5rem;\n}\n\n/* Flexbox 居中万能公式 */\n.center-all {\n  display: flex;\n  place-items: center; /* Grid 也能用 */\n}\n```"

	return "# CSS Grid 与 Flexbox 布局终极对比\n\n" +
		"## 核心区别\n\n" +
		"| 维度 | Flexbox | Grid |\n" +
		"|------|---------|------|\n" +
		"| 布局方向 | 一维（行 或 列） | 二维（行 和 列） |\n" +
		"| 设计哲学 | 内容驱动 | 布局驱动 |\n" +
		"| 对齐方式 | 主轴/交叉轴 | 行/列轨道 |\n" +
		"| 自适应 | flex-grow/shrink | fr 单位 |\n" +
		"| 间距控制 | gap（较新） | gap（原生支持好） |\n\n" +
		tipBlock + "\n\n" +
		"## 代码对比\n\n" +
		code1 + "\n\n" +
		"## 实用技巧\n\n" +
		code2 + "\n\n" +
		"## 如何选择\n\n" +
		"- **导航栏、工具栏、卡片列表** → Flexbox\n" +
		"- **页面骨架、仪表盘、图片画廊** → Grid\n" +
		"- **组件内部对齐** → Flexbox\n" +
		"- **复杂网格布局** → Grid\n\n" +
		"## 响应式断点设计\n\n" +
		"对于响应式布局，常用断点公式为：\n\n" +
		"$$\n\\text{列数} = \\lfloor \\frac{\\text{容器宽度}}{\\text{最小列宽} + \\text{gap}} \\rfloor\n$$\n\n" +
		"Grid 的 `auto-fill` + `minmax()` 天然实现了这个公式：\n\n" +
		"`grid-template-columns: repeat(auto-fill, minmax(300px, 1fr))`"
}

func articleK8s() string {
	mermaidK8s := ":::mermaid\ngraph TD\n    U[用户请求] --> I[Ingress Controller]\n    I --> S[Service]\n    S --> P1[Pod 1]\n    S --> P2[Pod 2]\n    S --> P3[Pod 3]\n    P1 --> C1[Container: App]\n    P2 --> C2[Container: App]\n    P3 --> C3[Container: App]\n\n    subgraph Worker Node 1\n        P1\n        P2\n    end\n    subgraph Worker Node 2\n        P3\n    end\n:::"
	noteBlock := ":::note\nKubernetes 简称 K8s（K + 8 个字母 + s），是 Google 开源的容器编排平台。\n:::"
	code1 := "```yaml\napiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: blog-app\nspec:\n  replicas: 3\n  selector:\n    matchLabels:\n      app: blog\n  template:\n    metadata:\n      labels:\n        app: blog\n    spec:\n      containers:\n        - name: blog\n          image: gulu-blog:latest\n          ports:\n            - containerPort: 8080\n          resources:\n            requests:\n              memory: '128Mi'\n              cpu: '100m'\n            limits:\n              memory: '256Mi'\n              cpu: '500m'\n```"
	code2 := "```yaml\napiVersion: v1\nkind: Service\nmetadata:\n  name: blog-service\nspec:\n  selector:\n    app: blog\n  ports:\n    - port: 80\n      targetPort: 8080\n  type: ClusterIP\n```"
	code3 := "```yaml\napiVersion: networking.k8s.io/v1\nkind: Ingress\nmetadata:\n  name: blog-ingress\nspec:\n  rules:\n    - host: blog.example.com\n      http:\n        paths:\n          - path: /\n            pathType: Prefix\n            backend:\n              service:\n                name: blog-service\n                port:\n                  number: 80\n```"

	return "# Kubernetes 入门：从 Pod 到 Service\n\n" +
		"## 架构概览\n\n" +
		mermaidK8s + "\n\n" +
		"## 核心概念\n\n" +
		"### Pod — 最小部署单元\n\n" +
		noteBlock + "\n\n" +
		"### Deployment — 声明式应用管理\n\n" +
		code1 + "\n\n" +
		"### Service — 稳定网络端点\n\n" +
		code2 + "\n\n" +
		"### Ingress — 外部流量入口\n\n" +
		code3 + "\n\n" +
		"## 资源配额计算\n\n" +
		"集群资源分配遵循**装箱问题（Bin Packing Problem）**。给定 $n$ 个 Pod，每个 Pod 的资源需求为 $r_i = (m_i, c_i)$（内存和 CPU），节点容量为 $C = (M, \\text{CPU})$，目标是：\n\n" +
		"$$\n\\min_{k} \\sum_{j=1}^{k} \\text{Node}_j \\quad \\text{s.t.} \\quad \\sum_{i \\in \\text{Node}_j} r_i \\leq C, \\; \\forall j\n$$\n\n" +
		"K8s 的调度器使用启发式算法（优先级排序 + 过滤 + 打分）近似求解这个 NP-hard 问题。"
}

func articleYearReview() string {
	return `# 程序员的 2024 年度回顾

## 技术成长

这一年深入学习了 Go 语言和云原生技术，参与了多个开源项目。

## 开源贡献

在 GitHub 上贡献了 200+ commits，维护了 3 个开源项目。

## 生活感悟

保持学习和生活的平衡很重要。

## 新年展望

- 深入学习 Rust
- 参与更多开源社区活动
- 坚持技术写作`
}

func articleGoConcurrency() string {
	mermaidChannel := ":::mermaid\nsequenceDiagram\n    participant M as Main Goroutine\n    participant W as Worker Pool\n    participant J as Job Queue\n\n    M->>J: 推送 100 个任务\n    J-->>W: 从 channel 取出任务\n    W->>W: 处理任务\n    W-->>M: 通过 Result Channel 返回\n    Note over M,W: N 个 Worker 并发消费\n:::"
	warningBlock := ":::warning\n不要在 channel 上使用 range 和 close 混用时忘记 break，否则会导致 nil channel 上的永久阻塞。\n:::"
	code1 := "```go\npackage main\n\nimport (\n    \"fmt\"\n    \"sync\"\n    \"time\"\n)\n\nfunc main() {\n    var wg sync.WaitGroup\n\n    for i := 0; i < 5; i++ {\n        wg.Add(1)\n        go func(id int) {\n            defer wg.Done()\n            fmt.Printf(\"Worker %d starting\\n\", id)\n            time.Sleep(time.Second)\n            fmt.Printf(\"Worker %d done\\n\", id)\n        }(i)\n    }\n\n    wg.Wait()\n    fmt.Println(\"All workers completed\")\n}\n```"
	code2 := "```go\n// 带缓冲的 channel 作为任务队列\njobs := make(chan int, 100)\nresults := make(chan int, 100)\n\n// 启动 3 个 worker\nfor w := 1; w <= 3; w++ {\n    go worker(w, jobs, results)\n}\n\n// 发送 9 个任务\nfor j := 1; j <= 9; j++ {\n    jobs <- j\n}\nclose(jobs)\n\n// 收集结果\nfor r := 1; r <= 9; r++ {\n    <-results\n}\n```"
	code3 := "```go\nselect {\ncase result := <-ch1:\n    fmt.Println(\"received from ch1:\", result)\ncase result := <-ch2:\n    fmt.Println(\"received from ch2:\", result)\ncase <-time.After(2 * time.Second):\n    fmt.Println(\"timeout!\")\ndefault:\n    fmt.Println(\"no data ready\")\n}\n```"

	return "# Go 语言并发编程：goroutine 与 channel\n\n" +
		"## Worker Pool 模式\n\n" +
		mermaidChannel + "\n\n" +
		"## Goroutine — 轻量级线程\n\n" +
		"Go 的 goroutine 初始栈大小仅 $2\\text{KB}$（可动态增长到 $1\\text{GB}$），创建一个 goroutine 的开销约 $\\sim 200\\text{ns}$，远小于操作系统线程的 $\\sim 1\\mu\\text{s}$。\n\n" +
		code1 + "\n\n" +
		"## Channel — goroutine 间通信\n\n" +
		code2 + "\n\n" +
		"## Select — 多路复用\n\n" +
		code3 + "\n\n" +
		warningBlock + "\n\n" +
		"## 并发性能模型\n\n" +
		"Go 的并发模型遵循 **CSP（Communicating Sequential Processes）** 理论。对于 $N$ 个 worker 处理 $M$ 个任务的吞吐量，理论最优值为：\n\n" +
		"$$\n\\text{Throughput} = \\min\\left(N \\cdot \\frac{1}{\\bar{T}_{\\text{task}}}, \\; \\frac{M}{T_{\\text{total}}}\\right)\n$$\n\n" +
		"其中 $\\bar{T}_{\\text{task}}$ 为平均任务处理时间。最优 worker 数 $N^{\\*}$ 满足：\n\n" +
		"$$\nN^{\\*} = \\left\\lfloor \\frac{M \\cdot \\bar{T}_{\\text{task}}}{T_{\\text{deadline}}} \\right\\rfloor + 1\n$$\n\n" +
		"Go 的并发哲学：不要通过共享内存来通信，而要通过通信来共享内存。"
}

func articleOpenSource() string {
	return `# 开源博客系统 gulu-blog-pro 开发纪实

## 项目背景

作为一个程序员，拥有自己的博客是一件很酷的事情。

## 技术选型

- 前端：Vue 3 + TypeScript
- 后端：Go + Gin
- 数据库：MongoDB
- 缓存：Redis

## 架构设计

采用前后端分离架构，RESTful API 风格，JWT 认证。

## 功能特性

文章管理、分类标签、评论系统、数据统计、SEO 优化等。`
}

func articleVue3Lib() string {
	return `# 从零搭建 Vue 3 组件库

## 环境搭建

使用 Vite + Vue 3 + TypeScript 作为组件库的开发基础。

## 组件设计原则

- 单一职责
- 可组合性
- 无障碍访问

## 打包发布

使用 Rollup 进行打包，发布到 npm 仓库。`
}
