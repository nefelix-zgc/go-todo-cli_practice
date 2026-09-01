//菜单的相关功能显示及跳转
package main

import(
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)

//readInt 循环读取，直到用户输入一个有效的整数
func readInt(prompt string) int {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(prompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("读取输入失败，请重试")
			continue
		}
		input = strings.TrimSpace(input)
		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("请输入有效数字")
			continue
		}
		return num
	}
}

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
	return readInt("")
}