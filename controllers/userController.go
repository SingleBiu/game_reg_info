/*
 * @Author: SingleBiu
 * @Date: 2025-05-23 14:18:57
 * @LastEditors: SingleBiu
 * @LastEditTime: 2025-10-28 21:37:00
 * @Description: file content
 */
package controllers

import (
	"fmt"
	"log"
	"regInfo/models"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/elastic/go-elasticsearch/v8"
)

type UsrController struct {
	beego.Controller
}

// 搜索结果结构体（用于解析 Elasticsearch 响应）
type SearchResult struct {
	Hits struct {
		Hits []struct {
			Source models.Person `json:"_source"` // 实际的文档数据
		} `json:"hits"`
	} `json:"hits"`
}

func (c *UsrController) Get() {
	c.TplName = "Check.html"
}

func (c *UsrController) HandleUsrPost() {
	//1.拿到数据
	Name := c.GetString("Name")
	ID := c.GetString("ID")
	println(Name, ID)
	//2.对数据进行校验
	if Name == "" || ID == "" {
		c.Ctx.WriteString("未填写完全")
		c.Ctx.WriteString("请补全信息")
		c.Redirect("/Check", 302)
		return
	}
	// 1. 配置 Elasticsearch 连接
	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
		// 认证信息（如有）
		// Username: "elastic",
		// Password: "your-password",
	}

	// 2. 初始化客户端
	es, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("初始化客户端失败: %v", err)
	}

	indexName := "person"
	//校验数据库中是否有该数据
	person, err := models.QueryByID(es, indexName, ID)
	//有则直接跳转登录
	if err != nil {
		log.Printf("ID 查询失败: %v", err)
	} else if person.ID != "" {
		fmt.Printf("找到数据: ID=%s, Name=%s\n", person.ID, person.Name)
		c.Redirect("/login", 302)
	} else {
		fmt.Println("未找到对应 ID 的数据")
		c.Redirect("/Check", 302)
	}
	singlePerson := models.Person{
		ID:   ID,
		Name: Name,
	}
	if err := models.InsertSingle(es, indexName, singlePerson); err != nil {
		log.Printf("单条插入失败: %v", err)
	} else {
		fmt.Println("单条数据插入成功")
	}

	//4.返回登陆界面
	c.TplName = "success.html"

}

func (c *UsrController) ShowRegister() {
	c.TplName = "success.html"
}
