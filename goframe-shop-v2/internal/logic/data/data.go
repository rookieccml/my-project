package logic

import (
	"context"
	"goframe-shop-v2/internal/dao"
	"goframe-shop-v2/internal/model"
	"goframe-shop-v2/internal/service"
	"goframe-shop-v2/utility"

	"github.com/gogf/gf/v2/os/gtime"
)

type sData struct {
}

func init() {
	service.RegisterData(New())
}

func New() *sData {
	return &sData{}
}

func (s *sData) DataHead(ctx context.Context) (out *model.DataHeadOutPut, err error) {
	return &model.DataHeadOutPut{
		TodayOrderCount: s.todayOrderCount(ctx),
		DAU:             utility.RandInt(1000),
		ConversionRate:  utility.RandInt(50),
	}, nil
}

// 查询今日订单总数
func (s *sData) todayOrderCount(ctx context.Context) (count int) {
	count, err := dao.OrderInfo.Ctx(ctx).WhereBetween(
		dao.OrderInfo.Columns().CreatedAt,
		gtime.Now().StartOfDay(),
		gtime.Now().EndOfDay()).Count(dao.OrderInfo.Columns().Id)
	if err != nil {
		return -1
	}
	return count
}
