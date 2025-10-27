package model

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

type FileUploadInput struct {
	File       *ghttp.UploadFile
	Name       string
	RandomName bool
}

type FileUploadOutput struct {
	Id   uint   `json:"id" dc:"文件ID"`
	Name string `json:"name" dc:"文件名"`
	Src  string `json:"src" dc:"文件路径"`
	Url  string `json:"url" dc:"文件地址"`
}
