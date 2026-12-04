package service

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/model"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/pkg/response"
	"gitee.com/Gulu_Lv/gulu-blog-pro-oss/internal/repository"
)

type NavMenuService struct {
	navMenuRepo *repository.NavMenuRepository
}

func NewNavMenuService(navMenuRepo *repository.NavMenuRepository) *NavMenuService {
	return &NavMenuService{navMenuRepo: navMenuRepo}
}

func (s *NavMenuService) List(ctx context.Context) ([]model.NavMenuTreeItem, error) {
	items, err := s.navMenuRepo.FindAll(ctx)
	if err != nil {
		return nil, response.ErrInternal("获取导航菜单失败")
	}
	return s.buildTree(items), nil
}

func (s *NavMenuService) Create(ctx context.Context, req *model.CreateNavMenuRequest) (*model.NavMenu, error) {
	item := &model.NavMenu{
		Label:     req.Label,
		Type:      req.Type,
		URL:       req.URL,
		Target:    req.Target,
		SortOrder: req.SortOrder,
		Icon:      req.Icon,
	}

	if req.ParentID != "" {
		pid, err := primitive.ObjectIDFromHex(req.ParentID)
		if err != nil {
			return nil, response.ErrBadRequest("无效的父级ID")
		}
		parent, err := s.navMenuRepo.FindByID(ctx, pid)
		if err != nil {
			return nil, response.ErrBadRequest("父级菜单不存在")
		}
		if parent.ParentID != nil {
			return nil, response.ErrBadRequest("不支持三级菜单")
		}
		item.ParentID = &pid
	}

	if item.Target == "" {
		item.Target = "_self"
	}

	if err := s.navMenuRepo.Create(ctx, item); err != nil {
		return nil, response.ErrInternal("创建导航菜单失败")
	}
	return item, nil
}

func (s *NavMenuService) Update(ctx context.Context, id primitive.ObjectID, req *model.CreateNavMenuRequest) (*model.NavMenu, error) {
	update := bson.M{
		"label":      req.Label,
		"type":       req.Type,
		"url":        req.URL,
		"target":     req.Target,
		"sort_order": req.SortOrder,
		"icon":       req.Icon,
	}

	if req.ParentID != "" {
		pid, err := primitive.ObjectIDFromHex(req.ParentID)
		if err != nil {
			return nil, response.ErrBadRequest("无效的父级ID")
		}
		if pid == id {
			return nil, response.ErrBadRequest("不能将自己设为父级")
		}
		parent, err := s.navMenuRepo.FindByID(ctx, pid)
		if err != nil {
			return nil, response.ErrBadRequest("父级菜单不存在")
		}
		if parent.ParentID != nil {
			return nil, response.ErrBadRequest("不支持三级菜单")
		}
		update["parent_id"] = pid
	} else {
		update["parent_id"] = nil
	}

	if req.Target == "" {
		update["target"] = "_self"
	}

	if err := s.navMenuRepo.Update(ctx, id, update); err != nil {
		return nil, response.ErrInternal("更新导航菜单失败")
	}
	return s.navMenuRepo.FindByID(ctx, id)
}

func (s *NavMenuService) Delete(ctx context.Context, id primitive.ObjectID) error {
	// Delete children first
	if err := s.navMenuRepo.DeleteByParentID(ctx, id); err != nil {
		return response.ErrInternal("删除子菜单失败")
	}
	if err := s.navMenuRepo.Delete(ctx, id); err != nil {
		return response.ErrInternal("删除导航菜单失败")
	}
	return nil
}

func (s *NavMenuService) Reorder(ctx context.Context, req *model.ReorderNavMenuRequest) error {
	items := make([]model.NavMenu, 0, len(req.Items))
	for _, r := range req.Items {
		id, err := primitive.ObjectIDFromHex(r.ID)
		if err != nil {
			return response.ErrBadRequest("无效的菜单ID: " + r.ID)
		}
		item := model.NavMenu{
			ID:        id,
			SortOrder: r.SortOrder,
		}
		if r.ParentID != "" {
			pid, err := primitive.ObjectIDFromHex(r.ParentID)
			if err != nil {
				return response.ErrBadRequest("无效的父级ID: " + r.ParentID)
			}
			item.ParentID = &pid
		}
		items = append(items, item)
	}
	if err := s.navMenuRepo.BatchUpdateOrder(ctx, items); err != nil {
		return response.ErrInternal("更新排序失败")
	}
	return nil
}

func (s *NavMenuService) buildTree(items []model.NavMenu) []model.NavMenuTreeItem {
	childrenMap := make(map[string][]model.NavMenuTreeItem)
	var roots []model.NavMenuTreeItem

	for _, item := range items {
		treeItem := model.NavMenuTreeItem{
			ID:        item.ID,
			Label:     item.Label,
			Type:      item.Type,
			URL:       item.URL,
			Target:    item.Target,
			Icon:      item.Icon,
			SortOrder: item.SortOrder,
			Children:  []model.NavMenuTreeItem{},
		}
		if item.ParentID != nil {
			childrenMap[item.ParentID.Hex()] = append(childrenMap[item.ParentID.Hex()], treeItem)
		} else {
			roots = append(roots, treeItem)
		}
	}

	for i := range roots {
		if children, ok := childrenMap[roots[i].ID.Hex()]; ok {
			roots[i].Children = children
		}
	}
	return roots
}
