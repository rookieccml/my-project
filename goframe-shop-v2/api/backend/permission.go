package backend

import (
	"github.com/gogf/gf/v2/frame/g"
)

type PermissionReq struct {
	g.Meta `path:"/backend/permission/add" tags:"permission" method:"post" desc:"添加权限"`
	Name   string `json:"name" v:"required#权限名称不能为空" dc:"权限名称"`
	Path   string `json:"path" dc:"权限路径"`
}

type PermissionRes struct {
	PermissionId int `json:"permission_id"`
}

type PermissionDeleteReq struct {
	g.Meta `path:"/backend/permission/delete" method:"delete" tags:"permission" desc:"删除权限"`
	Id     uint `json:"id" v:"min:1#请选择需要删除的权限 required#权限名称不能为空" dc:"权限id"`
}

type PermissionDeleteRes struct{}

type PermissionUpdateReq struct {
	g.Meta `path:"/backend/permission/update/{Id}" method:"post" tags:"permission" desc:"修改权限"`
	Id     uint   `json:"id"      v:"required#权限id不能为空" desc:"权限Id"`
	Name   string `json:"name" v:"required#权限名称不能为空" dc:"权限名称"`
	Path   string `json:"path" dc:"权限路径"`
}

type PermissionUpdateRes struct {
	Id uint `json:"id"`
}

type PermissionGetListCommonReq struct {
	g.Meta `path:"/backend/permission/list" method:"get" tags:"permission" summary:"权限列表接口"`
	CommonPaginationReq
}

type PermissionGetListCommonRes struct {
	List  interface{} `json:"list" description:"列表"`
	Page  int         `json:"page" description:"分页码"`
	Size  int         `json:"size" description:"分页数量"`
	Total int         `json:"total" description:"数据总数"`
}
