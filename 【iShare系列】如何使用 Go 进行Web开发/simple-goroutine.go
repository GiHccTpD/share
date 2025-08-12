package main

import (
    "fmt"
    "time"
)

func sayHello() {
    fmt.Println("Hello, Goroutine!")
}

func main() {
    go sayHello() // 启动一个新的 goroutine
    fmt.Println("Hello, Main Function!")

    // 等待 goroutine 执行完成（示例中简化等待时间）
    time.Sleep(time.Second)
}
