package service

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type CommentService struct {
	commentRepo *repository.CommentRepository
	articleRepo *repository.ArticleRepository
}

func NewCommentService(commentRepo *repository.CommentRepository, articleRepo *repository.ArticleRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo, articleRepo: articleRepo}
}

// CheckArticleAccess applies the same visibility and password boundary as the body.
func (s *CommentService) CheckArticleAccess(ctx context.Context, articleID primitive.ObjectID, password string) error {
	article, err := s.articleRepo.FindPublishedByID(ctx, articleID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return response.ErrNotFound("文章不存在")
		}
		return response.ErrInternal("校验文章访问权限失败")
	}
	if article.PasswordProtected() && (password == "" || bcrypt.CompareHashAndPassword([]byte(article.Password), []byte(password)) != nil) {
		return response.ErrForbidden("请先解锁文章后再访问评论")
	}
	return nil
}

func (s *CommentService) GetByArticle(ctx context.Context, articleID primitive.ObjectID, password string) ([]model.CommentPublic, error) {
	if err := s.CheckArticleAccess(ctx, articleID, password); err != nil {
		return nil, err
	}
	comments, err := s.commentRepo.FindByArticle(ctx, articleID)
	if err != nil {
		return nil, response.ErrInternal("获取评论失败")
	}
	return buildCommentTree(comments), nil
}

func (s *CommentService) Create(ctx context.Context, articleID primitive.ObjectID, req *model.CreateCommentRequest, password string) (*model.Comment, error) {
	if err := s.CheckArticleAccess(ctx, articleID, password); err != nil {
		return nil, err
	}
	comment := &model.Comment{
		ArticleID: articleID,
		Nickname:  req.Nickname,
		Email:     req.Email,
		Content:   req.Content,
		Status:    "pending",
	}
	if req.ReplyTo != "" {
		replyToID, err := primitive.ObjectIDFromHex(req.ReplyTo)
		if err != nil {
			return nil, response.ErrBadRequest("无效的回复对象")
		}
		parent, err := s.commentRepo.FindByID(ctx, replyToID)
		if err != nil || parent.ArticleID != articleID || parent.Status != "approved" {
			return nil, response.ErrBadRequest("回复对象不存在或不可回复")
		}
		comment.ReplyTo = &replyToID
	}

	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, response.ErrInternal("提交评论失败")
	}
	return comment, nil
}

func (s *CommentService) ListAll(ctx context.Context, page, pageSize int64, status string) ([]model.Comment, int64, error) {
	comments, total, err := s.commentRepo.FindAll(ctx, page, pageSize, status)
	if err != nil {
		return nil, 0, response.ErrInternal("获取评论列表失败")
	}
	return comments, total, nil
}

func (s *CommentService) UpdateStatus(ctx context.Context, id primitive.ObjectID, status string) error {
	if err := s.commentRepo.UpdateStatus(ctx, id, status); err != nil {
		return response.ErrInternal("更新评论状态失败")
	}

	// If approved, increment article comment count
	if status == "approved" {
		comment, err := s.commentRepo.FindByID(ctx, id)
		if err == nil {
			s.articleRepo.IncCommentCount(context.Background(), comment.ArticleID, 1)
		}
	}
	return nil
}

func (s *CommentService) Reply(ctx context.Context, id primitive.ObjectID, reply string) error {
	if err := s.commentRepo.SetAdminReply(ctx, id, reply); err != nil {
		return response.ErrInternal("回复评论失败")
	}
	return nil
}

func (s *CommentService) Delete(ctx context.Context, id primitive.ObjectID) error {
	comment, err := s.commentRepo.FindByID(ctx, id)
	if err != nil {
		return response.ErrNotFound("评论不存在")
	}
	if comment.Status == "approved" {
		s.articleRepo.IncCommentCount(context.Background(), comment.ArticleID, -1)
	}
	if err := s.commentRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除评论失败")
	}
	return nil
}

// buildCommentTree converts a flat list of approved comments into a two-level
// tree structure. Top-level comments (no reply_to) become parents; ALL replies
// (regardless of how deep the reply_to chain is) are flattened under their
// top-level ancestor. This prevents infinite nesting / layout overflow.
// Each reply carries reply_to_nickname so the frontend can show "回复 @xxx".
func buildCommentTree(flat []model.Comment) []model.CommentPublic {
	// Build lookup maps by ID.
	byID := make(map[string]*model.Comment)
	for i := range flat {
		byID[flat[i].ID.Hex()] = &flat[i]
	}

	// findRoot walks the reply_to chain until it finds a top-level comment.
	var findRoot func(id string) string
	findRoot = func(id string) string {
		c, ok := byID[id]
		if !ok || c.ReplyTo == nil {
			return id
		}
		parentHex := c.ReplyTo.Hex()
		parent, ok2 := byID[parentHex]
		if !ok2 || parent.ReplyTo == nil {
			return parentHex
		}
		return findRoot(parentHex)
	}

	// Map root ID → its replies, and collect roots.
	repliesMap := make(map[string][]model.CommentPublicReply)
	var roots []model.CommentPublic

	for _, c := range flat {
		replyToID := ""
		if c.ReplyTo != nil {
			replyToID = c.ReplyTo.Hex()
		}

		if replyToID == "" {
			// Top-level comment.
			pub := model.CommentPublic{
				ID:        c.ID.Hex(),
				ArticleID: c.ArticleID.Hex(),
				Nickname:  c.Nickname,
				Content:   c.Content,
				ReplyTo:   "",
				Replies:   []model.CommentPublicReply{},
				CreatedAt: c.CreatedAt.Format(time.RFC3339),
			}
			// Inject admin reply if present.
			if c.AdminReply != "" {
				pub.Replies = append(pub.Replies, model.CommentPublicReply{
					ID:        c.ID.Hex() + "_admin",
					Nickname:  "博主",
					Content:   c.AdminReply,
					ReplyTo:   c.ID.Hex(),
					IsAdmin:   true,
					CreatedAt: c.CreatedAt.Format(time.RFC3339),
				})
			}
			roots = append(roots, pub)
		} else {
			// Reply: resolve its top-level ancestor.
			rootID := findRoot(c.ID.Hex())
			// Get the nickname of whoever this reply is directly addressing.
			replyToNickname := ""
			if parent, ok := byID[replyToID]; ok {
				replyToNickname = parent.Nickname
			}
			repliesMap[rootID] = append(repliesMap[rootID], model.CommentPublicReply{
				ID:              c.ID.Hex(),
				Nickname:        c.Nickname,
				Content:         c.Content,
				ReplyTo:         replyToID,
				ReplyToNickname: replyToNickname,
				IsAdmin:         false,
				CreatedAt:       c.CreatedAt.Format(time.RFC3339),
			})
		}
	}

	// Attach all replies to their root comment.
	for i := range roots {
		if replies, ok := repliesMap[roots[i].ID]; ok {
			roots[i].Replies = append(roots[i].Replies, replies...)
		}
	}

	return roots
}
