package main
import (
	"fmt"
	"sync"
	"sort"
	"time"
)

type Task struct {
	ID int
	Value int
}

type Result struct {
	TaskID int
	Output int
	Err error
}

func worker(id int, tasks <-chan Task, results chan<-Result){
	for task := range tasks{
		fmt.Printf("worker %d processing task %d\n",id,task.ID)
		time.Sleep(100 * time.Millisecond)
		if task.Value < 0 {
	results <- Result{TaskID: task.ID, Err: fmt.Errorf("negative value: %d", task.Value)}
	continue
}
		results <- Result{TaskID:task.ID,Output:task.Value*task.Value}
	}
}

func runPool(numWorkers int, tasks []Task) []Result {
	taskCh := make(chan Task)
	resultCh := make(chan Result, len(tasks))
	var wg sync.WaitGroup
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(id, taskCh, resultCh)
		}(i)
	}
	go func() {
		for _, task := range tasks {
			taskCh <- task
		}
		close(taskCh)
	}()
	go func() {
		wg.Wait()
		close(resultCh)
	}()
	var results []Result
	for r := range resultCh {
		results = append(results, r)
	}
	return results
}

func main() {
	tasks := make([]Task, 0, 9)
	for i := 1; i <= 9; i++ {
		tasks = append(tasks, Task{ID: i, Value: i})
	}
	results := runPool(3, tasks)
	sum := 0
	sort.Slice(results, func(i, j int) bool {
	return results[i].TaskID < results[j].TaskID
})
for _, r := range results {
	if r.Err != nil {
		fmt.Printf("task %d error: %v\n", r.TaskID, r.Err)
		continue
	}
	fmt.Printf("task %d output: %d\n", r.TaskID, r.Output)
	sum += r.Output
}
	
	fmt.Println("sum:", sum)

	start := time.Now()
runPool(1, tasks)
fmt.Println("1 worker:", time.Since(start))
start = time.Now()
runPool(3, tasks)
fmt.Println("3 workers:", time.Since(start))
}