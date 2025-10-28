/*
 * @Author: SingleBiu
 * @Date: 2024-11-17 12:14:19
 * @LastEditors: SingleBiu
 * @LastEditTime: 2025-10-28 21:44:59
 * @Description: Elasticsearch Person 模型操作
 */
package models

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	_ "github.com/go-sql-driver/mysql"
)

// Person 定义数据结构（对应索引中的字段）
type Person struct {
	ID   string `json:"id"`   // 唯一标识
	Name string `json:"name"` // 姓名
}

// SearchResult 搜索结果结构体（用于解析 Elasticsearch 响应）
type SearchResult struct {
	Hits struct {
		Hits []struct {
			Source Person `json:"_source"` // 实际的文档数据
		} `json:"hits"`
	} `json:"hits"`
}

// -------------------------- 索引创建 --------------------------
// 索引映射配置：专门存储姓名和ID
const indexMapping = `
{
  "settings": {
    "number_of_shards": 1,    
    "number_of_replicas": 0   
  },
  "mappings": {
    "properties": {
      "id": {
        "type": "keyword"  
      },
      "name": {
        "type": "text",    
        "analyzer": "ik_max_word",  
        "fields": {
          "keyword": {
            "type": "keyword"  
          }
        }
      }
    }
  }
}
`

// CreatePersonIndex 手动创建 person 索引（需在主程序中调用）
func CreatePersonIndex(es *elasticsearch.Client, indexName string) error {
	// 1. 检查索引是否已存在
	existsReq := esapi.IndicesExistsRequest{Index: []string{indexName}}
	existsRes, err := existsReq.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("检查索引存在失败: %v", err)
	}
	defer existsRes.Body.Close()

	// 2. 索引已存在：打印日志并跳过
	if existsRes.StatusCode == 200 {
		log.Printf("索引 '%s' 已存在，无需重复创建\n", indexName)
		return nil
	}
	// 3. 索引状态异常（非 404）：返回错误
	if existsRes.StatusCode != 404 {
		return fmt.Errorf("检查索引状态异常: %s", existsRes.Status())
	}

	// 4. 索引不存在：创建索引
	createReq := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  strings.NewReader(indexMapping),
	}
	createRes, err := createReq.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("创建索引失败: %v", err)
	}
	defer createRes.Body.Close()

	// 5. 解析创建结果
	var result map[string]interface{}
	if err := json.NewDecoder(createRes.Body).Decode(&result); err != nil {
		return fmt.Errorf("解析创建响应失败: %v", err)
	}
	if createRes.IsError() {
		return fmt.Errorf("创建索引失败: %s", result["error"].(map[string]interface{})["reason"])
	}

	log.Printf("索引 '%s' 创建成功！\n", indexName)
	return nil
}

// -------------------------- 数据插入 --------------------------
// InsertSingle 单条插入数据
func InsertSingle(es *elasticsearch.Client, indexName string, person Person) error {
	docBytes, err := json.Marshal(person)
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}

	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: person.ID,
		Body:       strings.NewReader(string(docBytes)),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("执行插入失败: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("插入失败，状态: %s", res.Status())
	}
	return nil
}

// InsertBatch 批量插入数据
func InsertBatch(es *elasticsearch.Client, indexName string, persons []Person) error {
	var bulkBody strings.Builder
	for _, p := range persons {
		// 1. 写入元数据
		meta := map[string]interface{}{
			"index": map[string]string{
				"_index": indexName,
				"_id":    p.ID,
			},
		}
		metaBytes, _ := json.Marshal(meta)
		bulkBody.WriteString(string(metaBytes) + "\n")

		// 2. 写入文档数据
		docBytes, _ := json.Marshal(p)
		bulkBody.WriteString(string(docBytes) + "\n")
	}

	req := esapi.BulkRequest{
		Body:    strings.NewReader(bulkBody.String()),
		Refresh: "true",
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("执行批量插入失败: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("批量插入失败，状态: %s", res.Status())
	}
	return nil
}

// -------------------------- 数据更新 --------------------------
// FullUpdate 全量更新（覆盖文档）
func FullUpdate(es *elasticsearch.Client, indexName string, person Person) error {
	docBytes, err := json.Marshal(person)
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}

	req := esapi.IndexRequest{
		Index:      indexName,
		DocumentID: person.ID,
		Body:       strings.NewReader(string(docBytes)),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("执行全量更新失败: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("全量更新失败，状态: %s", res.Status())
	}
	return nil
}

// PartialUpdate 部分更新（仅修改指定字段）
func PartialUpdate(es *elasticsearch.Client, indexName, id, newName string) error {
	updateBody := map[string]interface{}{
		"doc": map[string]interface{}{
			"name": newName,
		},
	}
	bodyBytes, err := json.Marshal(updateBody)
	if err != nil {
		return fmt.Errorf("构建更新体失败: %v", err)
	}

	req := esapi.UpdateRequest{
		Index:      indexName,
		DocumentID: id,
		Body:       strings.NewReader(string(bodyBytes)),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("执行部分更新失败: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("部分更新失败，状态: %s", res.Status())
	}
	return nil
}

// -------------------------- 数据删除 --------------------------
// DeleteByID 根据ID删除单条数据
func DeleteByID(es *elasticsearch.Client, indexName, id string) error {
	req := esapi.DeleteRequest{
		Index:      indexName,
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("执行删除失败: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return fmt.Errorf("ID为%s的数据不存在", id)
	}
	if res.IsError() {
		return fmt.Errorf("删除失败，状态: %s", res.Status())
	}
	return nil
}

// DeleteIndex 删除整个索引（谨慎使用）
func DeleteIndex(es *elasticsearch.Client, indexName string) error {
	req := esapi.IndicesDeleteRequest{
		Index: []string{indexName},
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return fmt.Errorf("执行删除索引失败: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return fmt.Errorf("索引'%s'不存在", indexName)
	}
	if res.IsError() {
		return fmt.Errorf("删除索引失败，状态: %s", res.Status())
	}
	return nil
}

// -------------------------- 数据查询 --------------------------
// QueryByID 根据ID精确查询
func QueryByID(es *elasticsearch.Client, indexName, id string) (Person, error) {
	var person Person
	req := esapi.GetRequest{
		Index:      indexName,
		DocumentID: id,
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return person, fmt.Errorf("执行查询失败: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return person, nil // 未找到返回空对象
	}
	if res.IsError() {
		return person, fmt.Errorf("查询失败，状态: %s", res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return person, fmt.Errorf("解析查询结果失败: %v", err)
	}

	source := result["_source"].(map[string]interface{})
	person.ID = source["id"].(string)
	person.Name = source["name"].(string)

	return person, nil
}

// QueryByName 根据姓名模糊查询
func QueryByName(es *elasticsearch.Client, indexName, name string) ([]Person, error) {
	var persons []Person
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match": map[string]interface{}{
				"name": name,
			},
		},
	}
	queryBytes, _ := json.Marshal(query)

	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  strings.NewReader(string(queryBytes)),
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return persons, fmt.Errorf("执行搜索失败: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return persons, fmt.Errorf("搜索失败，状态: %s", res.Status())
	}

	var result SearchResult
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return persons, fmt.Errorf("解析搜索结果失败: %v", err)
	}

	for _, hit := range result.Hits.Hits {
		persons = append(persons, hit.Source)
	}
	return persons, nil
}

// QueryAll 查询所有数据（数据量大时慎用）
func QueryAll(es *elasticsearch.Client, indexName string) ([]Person, error) {
	var persons []Person
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"match_all": map[string]interface{}{},
		},
	}
	queryBytes, _ := json.Marshal(query)

	req := esapi.SearchRequest{
		Index: []string{indexName},
		Body:  strings.NewReader(string(queryBytes)),
	}

	res, err := req.Do(context.Background(), es)
	if err != nil {
		return persons, fmt.Errorf("执行搜索失败: %v", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return persons, fmt.Errorf("搜索失败，状态: %s", res.Status())
	}

	var result SearchResult
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return persons, fmt.Errorf("解析搜索结果失败: %v", err)
	}

	for _, hit := range result.Hits.Hits {
		persons = append(persons, hit.Source)
	}
	return persons, nil
}
