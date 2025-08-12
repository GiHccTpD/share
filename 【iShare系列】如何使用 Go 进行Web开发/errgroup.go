package main

import (
    "fmt"
    "golang.org/x/sync/errgroup"
)

func worker(id int) error {
    if id%2 == 0 {
        return fmt.Errorf("error in worker %d", id) // 模拟错误
    }
    fmt.Printf("Worker %d completed\n", id)
    return nil
}

func main() {
    var g errgroup.Group

    for i := 0; i < 5; i++ {
        i := i // 防止闭包问题
        g.Go(func() error {
            return worker(i)
        })
    }

    if err := g.Wait(); err != nil {
        fmt.Println("Error:", err)
    } else {
        fmt.Println("All workers completed successfully")
    }
}
