package model

import "github.com/gogf/gf/v2/os/gtime"

type RoleCreateUpdateBase struct {
	Name string
	Desc string
}

type RoleCreateInput struct {
	RoleCreateUpdateBase
}

type RoleCreateOutput struct {
	RoleId int `json:"role_id"`
}

type RoleUpdateInput struct {
	RoleCreateUpdateBase
	Id uint
}

type RoleGetListInput struct {
	Page int // 分页号码
	Size int // 分页数量，最大50
	Sort int // 排序类型(0:最新, 默认。1:活跃, 2:热度)
}

type RoleGetListOutput struct {
	List  []RoleGetListOutputItem `json:"list" description:"列表"`
	Page  int                     `json:"page" description:"分页码"`
	Size  int                     `json:"size" description:"分页数量"`
	Total int                     `json:"total" description:"数据总数"`
}

type RoleGetListOutputItem struct {
	Id        uint        `json:"id"` // 自增ID
	Name      string      `json:"name"`
	Desc      string      `json:"desc"`
	CreatedAt *gtime.Time `json:"created_at"` // 创建时间
	UpdatedAt *gtime.Time `json:"updated_at"` // 修改时间
}

type RoleSearchOutputItem struct {
	RoleGetListOutputItem
}
