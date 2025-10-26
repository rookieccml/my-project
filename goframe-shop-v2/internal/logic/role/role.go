package logic

import (
	"context"
	"goframe-shop-v2/internal/dao"
	"goframe-shop-v2/internal/model"
	"goframe-shop-v2/internal/model/entity"
	"goframe-shop-v2/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type sRole struct{}

func init() {
	service.RegisterRole(New())
}

func New() *sRole {
	return &sRole{}
}

func (s *sRole) Create(ctx context.Context, in model.RoleCreateInput) (out model.RoleCreateOutput, err error) {
	lastInsertID, err := dao.RoleInfo.Ctx(ctx).Data(in).InsertAndGetId()
	if err != nil {
		return out, err
	}
	return model.RoleCreateOutput{RoleId: int(lastInsertID)}, err
}

func (s *sRole) Delete(ctx context.Context, id uint) error {
	return dao.RoleInfo.Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		// 删除角色
		_, err := dao.RoleInfo.Ctx(ctx).Where(g.Map{
			dao.RoleInfo.Columns().Id: id,
			//.Unscoped().Delete()这里加.Unscoped()就不是软删除，而是物理删除。
		}).Delete()
		return err
	})
}

func (s *sRole) Update(ctx context.Context, in model.RoleUpdateInput) error {
	return dao.RoleInfo.Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		_, err := dao.RoleInfo.
			Ctx(ctx).
			Data(in).
			FieldsEx(dao.RoleInfo.Columns().Id).
			Where(dao.RoleInfo.Columns().Id, in.Id).
			Update()
		return err
	})
}

func (s *sRole) GetList(ctx context.Context, in model.RoleGetListInput) (out *model.RoleGetListOutput, err error) {
	var (
		m = dao.RoleInfo.Ctx(ctx)
	)
	out = &model.RoleGetListOutput{
		Page: in.Page,
		Size: in.Size,
	}
	// 分配查询
	listModel := m.Page(in.Page, in.Size)

	// 执行查询
	var list []*entity.RoleInfo
	if err := listModel.Scan(&list); err != nil {
		return out, err
	}
	// 没有数据
	if len(list) == 0 {
		return out, nil
	}
	out.Total, err = m.Count()
	if err != nil {
		return out, err
	}
	if err := listModel.Scan(&out.List); err != nil {
		return out, err
	}
	return
}
