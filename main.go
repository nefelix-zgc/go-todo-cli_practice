package main

import (
	"fmt"
	"os"
	"bytes"
	"encoding/json"
)

type Task struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
}

func LoadFile(path string) ([]Task, error){
	data, err := os.ReadFile(path)
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		// 文件不存在或为空，创建默认配置
        fmt.Println("创建默认配置文件...")
        tasks := []Task{} // 空列表

		//写入默认json
		jsonData, _ := json.MarshalIndent(tasks, "", " ")
		if writeErr := os.WriteFile(path, jsonData, 0644); writeErr != nil {
            return nil, fmt.Errorf("写入文件失败: %w", writeErr)
        }

		fmt.Printf("已创建: %s\n", path)
        return tasks, nil
	}

	var loadedTasks []Task
	//正常解析已有文件
	err = json.Unmarshal(data, &loadedTasks)
	if err != nil {
		return nil, fmt.Errorf("解析 JSON 失败: %w", err)
	}

	return loadedTasks, nil

}

func main() {
	path := "D:/code/Project/practice/ToDoCLI/tasks.json"
	tasks, err := LoadFile(path)
	if err != nil {
        fmt.Println("错误:", err)
        return
    }
	Menu(tasks, path)
}