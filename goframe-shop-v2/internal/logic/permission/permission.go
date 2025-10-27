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

type sPermission struct{}

func init() {
	service.RegisterPermission(New())
}

func New() *sPermission {
	return &sPermission{}
}

func (s *sPermission) Create(ctx context.Context, in model.PermissionCreateInput) (out model.PermissionCreateOutput, err error) {
	lastInsertID, err := dao.PermissionInfo.Ctx(ctx).Data(in).InsertAndGetId()
	if err != nil {
		return out, err
	}
	return model.PermissionCreateOutput{PermissionId: int(lastInsertID)}, err
}

func (s *sPermission) Delete(ctx context.Context, id uint) error {
	return dao.PermissionInfo.Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		// 删除角色
		_, err := dao.PermissionInfo.Ctx(ctx).Where(g.Map{
			dao.PermissionInfo.Columns().Id: id,
			//.Unscoped().Delete()这里加.Unscoped()就不是软删除，而是物理删除。
		}).Delete()
		return err
	})
}

func (s *sPermission) Update(ctx context.Context, in model.PermissionUpdateInput) error {
	return dao.PermissionInfo.Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		_, err := dao.PermissionInfo.
			Ctx(ctx).
			Data(in).
			FieldsEx(dao.PermissionInfo.Columns().Id).
			Where(dao.PermissionInfo.Columns().Id, in.Id).
			Update()
		return err
	})
}

func (s *sPermission) GetList(ctx context.Context, in model.PermissionGetListInput) (out *model.PermissionGetListOutput, err error) {
	var (
		m = dao.PermissionInfo.Ctx(ctx)
	)
	out = &model.PermissionGetListOutput{
		Page: in.Page,
		Size: in.Size,
	}
	// 分配查询
	listModel := m.Page(in.Page, in.Size)

	// 执行查询
	var list []*entity.PermissionInfo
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
