/*
 * @Author: SingleBiu
 * @Date: 2025-10-06 18:47:19
 * @LastEditors: SingleBiu
 * @LastEditTime: 2025-10-28 21:40:52
 * @Description: file content
 */
package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
)

type LoginController struct {
	beego.Controller
}

func (c *LoginController) Get() {
	c.TplName = "Login.html"
}

func (c *LoginController) HandleLoginPost() {
	//1.拿到数据
	Name := c.GetString("Name")
	ID := c.GetString("ID")
	println(Name, ID)
	//2.对数据进行校验
	if Name == "" || ID == "" {
		c.Ctx.WriteString("未填写完全")
		c.Ctx.WriteString("请补全信息")
		c.Redirect("/Login", 302)
		return
	}

	//全部展示 不分页

}

func (c *LoginController) ShowRegister() {
	c.TplName = "Check.html"
}
