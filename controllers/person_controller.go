/*
 * @Author: SingleBiu
 * @Date: 2025-10-28 21:47:40
 * @LastEditors: SingleBiu
 * @LastEditTime: 2025-10-28 21:47:40
 * @Description: file content
 */
package controllers

import (
	"encoding/json"
	"regInfo/models" // 导入 ES Person 模型

	beego "github.com/beego/beego/v2/server/web"
	"github.com/elastic/go-elasticsearch/v8"
)

// PersonController 处理 Person 相关的 HTTP 请求
type PersonController struct {
	beego.Controller                       // 继承 Beego 的 Controller
	esClient         *elasticsearch.Client // ES 客户端
	indexName        string                // Person 索引名
}

// Prepare 前置方法：在每个请求处理前执行（初始化 ES 客户端和索引名）
func (c *PersonController) Prepare() {
	// 从 Beego 全局数据中获取 ES 客户端
	c.esClient = beego.GlobalData["esClient"].(*elasticsearch.Client)
	// 初始化索引名（与 models 中一致）
	c.indexName = "person"
}

// 1. 新增 Person（POST 请求：/person/add）
func (c *PersonController) AddPerson() {
	// 1. 解析请求体（JSON 格式）
	var person models.Person
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &person); err != nil {
		c.Data["json"] = map[string]string{"code": "400", "msg": "请求参数错误: " + err.Error()}
		c.ServeJSON()
		return
	}

	// 2. 调用 models 中的插入方法
	if err := models.InsertSingle(c.esClient, c.indexName, person); err != nil {
		c.Data["json"] = map[string]string{"code": "500", "msg": "新增失败: " + err.Error()}
		c.ServeJSON()
		return
	}

	// 3. 返回成功响应
	c.Data["json"] = map[string]string{"code": "200", "msg": "新增成功", "id": person.ID}
	c.ServeJSON()
}

// 2. 根据 ID 查询 Person（GET 请求：/person/get?id=p1001）
func (c *PersonController) GetPersonByID() {
	// 1. 从 URL 参数获取 ID
	personID := c.GetString("id")
	if personID == "" {
		c.Data["json"] = map[string]string{"code": "400", "msg": "请传入 person ID"}
		c.ServeJSON()
		return
	}

	// 2. 调用 models 中的查询方法
	person, err := models.QueryByID(c.esClient, c.indexName, personID)
	if err != nil {
		c.Data["json"] = map[string]string{"code": "500", "msg": "查询失败: " + err.Error()}
		c.ServeJSON()
		return
	}

	// 3. 处理未找到的情况
	if person.ID == "" {
		c.Data["json"] = map[string]string{"code": "404", "msg": "未找到该 Person"}
		c.ServeJSON()
		return
	}

	// 4. 返回查询结果
	c.Data["json"] = map[string]interface{}{
		"code": "200",
		"msg":  "查询成功",
		"data": person,
	}
	c.ServeJSON()
}

// 3. 其他接口：更新、删除、模糊查询（可参考上述逻辑扩展）
// 例如：更新 Person（PUT 请求：/person/update）
func (c *PersonController) UpdatePerson() {
	// 解析请求体（如 ID 和新姓名）
	var req struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &req); err != nil {
		c.Data["json"] = map[string]string{"code": "400", "msg": "参数错误: " + err.Error()}
		c.ServeJSON()
		return
	}

	// 调用部分更新方法
	if err := models.PartialUpdate(c.esClient, c.indexName, req.ID, req.Name); err != nil {
		c.Data["json"] = map[string]string{"code": "500", "msg": "更新失败: " + err.Error()}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]string{"code": "200", "msg": "更新成功"}
	c.ServeJSON()
}
