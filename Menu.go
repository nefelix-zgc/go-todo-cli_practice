//菜单的相关功能显示及跳转
package main

import(
	"fmt"
)

func Menu() {
	for {
		printMenuHeader()	//显示菜单
		choice := readChoice()//读取用户输入
		switch choice {
		case 1:
			addTask()
		case 2:
			queryTask()
		case 3:
			markTask()
		case 4:
			delTask()
		case 5:
			saveTask()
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