package main

import (
	_ "goframe-shop-v2/internal/logic"
	_ "goframe-shop-v2/internal/packed"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	//_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"goframe-shop-v2/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.New())
}
