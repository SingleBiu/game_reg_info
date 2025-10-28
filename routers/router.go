/*
 * @Author: SingleBiu
 * @Date: 2025-10-06 18:47:19
 * @LastEditors: SingleBiu
 * @LastEditTime: 2025-10-28 21:48:06
 * @Description: file content
 */
package routers

import (
	"regInfo/controllers" // 导入 PersonController

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	// 1. 创建 PersonController 的路由组（推荐，便于管理）
	personRouter := beego.NewNamespace("/person",
		// POST /person/add：新增 Person
		beego.NSPost("add", &controllers.PersonController{}, "AddPerson"),
		// GET /person/get：根据 ID 查询 Person
		beego.NSGet("get", &controllers.PersonController{}, "GetPersonByID"),
		// PUT /person/update：更新 Person 姓名
		beego.NSPut("update", &controllers.PersonController{}, "UpdatePerson"),
		// 可扩展：DELETE /person/delete?id=xxx（删除）、GET /person/list（查询所有）等
	)

	// 2. 将路由组注册到 Beego
	beego.AddNamespace(personRouter)
}
