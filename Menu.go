//菜单的相关功能显示及跳转
package main

import(
	"fmt"
)

func Menu(tasks []Task, path string) {
	for {
		printMenuHeader()	//显示菜单
		choice := readChoice()//读取用户输入
		switch choice {
		case 1:
			tasks = AddTasks(&tasks)		//添加任务
		case 2:
			QueryTasks(tasks)		//查看任务
		case 3:
			MarkTasks(tasks)		//标记任务完成
		case 4:
			DelTasks(&tasks)		//删除任务
		case 5:
			End(tasks, path)		//保存并退出
			return
		default:
			fmt.Println("无效选项，请重新输入")
		}
	}
}

//显示菜单
func printMenuHeader() {
	fmt.Println("==== Go Todo CLI ====")
	fmt.Println("1.添加任务")
	fmt.Println("2.查看任务")
	fmt.Println("3.标记任务完成")
	fmt.Println("4.删除任务")
	fmt.Println("5.保存并退出")
	fmt.Println("请选择操作：")
}

//读取用户输入
func readChoice() int {
	var choice int
	fmt.Scan(&choice)
	return choice
}