//执行退出步骤
package main

import (
	"fmt"
)

func End(tasks []Task, path string) {
	SaveTasks(tasks, path)
	fmt.Println("======Exit!======")
}
