# channel 示例代码

## 1. 数据交流：生产者 - 消费者模型

```go
package main

import (
 "fmt"
 "time"
)

func producer(ch chan int) {
 for i := 0; i < 5; i++ {
  fmt.Println("Producing:", i)
  ch <- i
  time.Sleep(time.Second)
 }
 close(ch)
}

func consumer(ch chan int) {
 for item := range ch {
  fmt.Println("Consuming:", item)
  time.Sleep(2 * time.Second)
 }
}

func main() {
 ch := make(chan int, 2) // 带缓冲区的 channel
 go producer(ch)
 consumer(ch)
}
```

在此示例中，producer 将数据发送到 channel ch，consumer 从 ch 中读取数据。多个 producer 和 consumer 也可以并发运行，解决生产者 - 消费者问题。

## 2. 数据传递：goroutine 间的数据转移

```go
package main

import (
 "fmt"
)

func sendData(ch chan string) {
 data := "Hello, Goroutine!"
 ch <- data
}

func receiveData(ch chan string) {
 data := <-ch
 fmt.Println("Received:", data)
}

func main() {
 ch := make(chan string)
 go sendData(ch)
 receiveData(ch)
}
```

此例中，一个 goroutine (sendData) 将数据发送到 channel，另一个 goroutine (receiveData) 接收数据，实现了数据的传递和拥有权的交接。

## 3. 信号通知：传递关闭信号

```go
package main

import (
 "fmt"
 "time"
)

func worker(ch chan bool) {
 fmt.Println("Worker is working...")
 time.Sleep(2 * time.Second)
 fmt.Println("Worker is done!")
 ch <- true
}

func main() {
 done := make(chan bool)
 go worker(done)
 <-done // 等待 worker 完成
 fmt.Println("Received worker completion signal.")
}
```

在此示例中，worker goroutine 执行完任务后发送 true 表示完成，main goroutine 接收到信号后继续执行。这种模式适合用作信号通知，例如表示任务完成或资源关闭。

## 4. 任务编排：顺序控制

```go
package main

import (
 "fmt"
)

func task1(ch chan bool) {
 fmt.Println("Task 1 completed")
 ch <- true
}

func task2(ch chan bool) {
 <-ch // 等待 task1 完成
 fmt.Println("Task 2 completed")
}

func main() {
 ch := make(chan bool)
 go task1(ch)
 go task2(ch)
 // 等待 task2 执行完毕
 time.Sleep(time.Second)
}
```

在此示例中，task2 等待 task1 完成后才开始执行，利用 channel 实现了任务的编排。

## 5. 锁：使用 channel 实现互斥锁

```go
package main

import (
 "fmt"
 "sync"
 "time"
)

type Mutex struct {
 ch chan struct{}
}

func NewMutex() *Mutex {
 return &Mutex{ch: make(chan struct{}, 1)}
}

func (m *Mutex) Lock() {
 m.ch <- struct{}{}
}

func (m *Mutex) Unlock() {
 <-m.ch
}

func main() {
 mu := NewMutex()
 var wg sync.WaitGroup
 for i := 0; i < 5; i++ {
  wg.Add(1)
  go func(id int) {
   defer wg.Done()
   mu.Lock()
   fmt.Printf("Goroutine %d acquired lock\n", id)
   time.Sleep(time.Second)
   fmt.Printf("Goroutine %d released lock\n", id)
   mu.Unlock()
  }(i)
 }
 wg.Wait()
}
```

在此示例中，Mutex 结构体使用带缓冲的 channel 实现了互斥锁，只有一个 goroutine 能够获得锁，保证了并发访问的互斥性。
