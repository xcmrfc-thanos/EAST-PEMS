package main

import (
	"east-pems/cmd"
)

//go:generate swag init --parseDependency --parseDepth=6 --instanceName admin -o ./docs/admin

// @title EAST-PEMS API
// @version 1.0.0
// @description 工程项目管理系统接口文档（基于 go-admin 二开）
// @contact.name xcmrfc
// @license.name MIT
// @license.url https://github.com/go-admin-team/go-admin/blob/master/LICENSE.md

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
func main() {
	cmd.Execute()
}
