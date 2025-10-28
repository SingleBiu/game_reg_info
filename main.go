/*
 * @Author: SingleBiu
 * @Date: 2025-10-06 18:47:19
 * @LastEditors: SingleBiu
 * @LastEditTime: 2025-10-28 21:46:12
 * @Description: file content
 */
package main

import (
	"log"
	"regInfo/models" // 导入你的 ES Person 模型包

	beego "github.com/beego/beego/v2/server/web"
	"github.com/elastic/go-elasticsearch/v8"
)

// 全局 ES 客户端（初始化后供全项目使用）
var globalESClient *elasticsearch.Client

func init() {
	// 1. 从 Beego 配置文件（如 app.conf）读取 ES 配置（推荐，避免硬编码）
	esAddr, _ := beego.AppConfig.String("es.address") // 读取 app.conf 中的 es.address
	// esUser, _ := beego.AppConfig.String("es.username") // 如有认证可添加
	// esPwd, _ := beego.AppConfig.String("es.password")

	// 2. 初始化 ES 客户端配置
	cfg := elasticsearch.Config{
		Addresses: []string{esAddr}, // 如：http://localhost:9200
		// 如有认证，解开注释
		// Username: esUser,
		// Password: esPwd,
	}

	// 3. 创建 ES 客户端
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("ES 客户端初始化失败: %v", err)
	}

	// 4. 验证客户端是否可用（可选，建议添加）
	res, err := client.Info()
	if err != nil || res.IsError() {
		log.Fatalf("ES 服务连接失败: %v", err)
	}
	defer res.Body.Close()

	// 5. 赋值给全局变量，供后续使用
	globalESClient = client

	// 6. 初始化 Person 索引（仅首次启动需要，索引已存在会自动跳过）
	indexName := "person" // 与 models 中定义的索引名一致
	if err := models.CreatePersonIndex(globalESClient, indexName); err != nil {
		log.Printf("Person 索引初始化警告: %v", err) // 非致命错误，仅警告
	}

	// 7. 将全局客户端挂载到 Beego 的 Input 或全局变量，供 Controller 调用
	// 方式1：存储到 Beego 的全局数据中
	beego.GlobalData["esClient"] = globalESClient
	// 方式2：直接通过包级变量调用（需在 Controller 中导入 main 包，或封装到工具包）
}

func main() {
	// 启动 Beego 服务
	beego.Run()
}
