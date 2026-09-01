package main

import (
	"fmt"
	"encoding/json"
	"os"
)


//添加任务
func AddTasks(tasks *[]Task) []Task{
	var newTask Task
	fmt.Println("请输入任务名称：")
	fmt.Scan(&newTask.Title)
	newID := len(*tasks) + 1
	newTask = Task{ID:newID, Title: newTask.Title, Done: false}
	*tasks = append(*tasks, newTask)
	return *tasks
}

//查看任务
func QueryTasks(tasks []Task) {
	for _, task := range tasks {
		fmt.Println("ID:", task.ID)
		fmt.Println("Title:", task.Title)
		fmt.Println("Done:", task.Done)
	}
}

//标记任务完成
func MarkTasks(tasks []Task) {
	fmt.Println("请输入已完成任务ID：")
	var id int
	fmt.Scan(&id)
	id = id - 1
	 if id < 0 || id >= len(tasks) {
        fmt.Println("无效的任务编号")
        return
    }
	tasks[id - 1].Done = true
	fmt.Println("已标记")
}

//删除任务
func DelTasks(tasks *[]Task) {
	fmt.Println("请输入删除任务的ID：")
	var id int
	fmt.Scan(&id)
	id = id - 1
	 if id < 0 || id >= len(*tasks) {
        fmt.Println("无效的任务编号")
        return
    }
	*tasks = append((*tasks)[:id], (*tasks)[id+1:]...)
	for i, _ := range *tasks {
		(*tasks)[i].ID = i + 1
	}
	fmt.Println("已删除")
}

//保存并退出
func SaveTasks(tasks []Task, path string) error {
	newTask, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		fmt.Errorf("序列化失败:%w", err)
		return err
	}

	err = os.WriteFile(path, newTask, 0644)
	if err != nil {
		fmt.Errorf("文件写入失败：%w", err)
		return err
	}
	fmt.Println("文件写入成功")
	return err
}
