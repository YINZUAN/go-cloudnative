package main
import (
	"fmt"
	"sync"
)

type SafeCounter struct{
	mu sync.Mutex
	n int
}

func (s *SafeCounter) Inc(){
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
}

func (s *SafeCounter) Value() int{
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}




func main(){
	//WaitGroup版三个工人
	/*ch := make(chan int, 3)
	var wg sync.WaitGroup
	for i:=1;i<=3;i++{
		wg.Add(1)
		go func(n int){
			defer wg.Done()
			ch <-n*n
		}(i)
	}
	go func(){
		wg.Wait()
		close(ch)
	}()

	sum := 0
	for v := range ch{
		sum+=v
	}
	fmt.Println(sum)  */


	//故意写一个数据竞态
	/*counter := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i:=0;i<100;i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			for j:=0;j<1000;j++{
			mu.Lock()
			counter++
			mu.Unlock()
		    }
		}()
	}
	wg.Wait()
	fmt.Println(counter)  */

	
	//sync.Once只做一次
	/*var once sync.Once
	var wg sync.WaitGroup
	for i:=0;i<5;i++{
		wg.Add(1)
		go func(n int){
			defer wg.Done()
			once.Do(func(){
				fmt.Println("init once")
			})
			fmt.Println("worker",n)
		}(i)
	}
	wg.Wait()  */


	//SafeCounter结构体
	var wg sync.WaitGroup
	counter := &SafeCounter{}
	for i:=0;i<10;i++{
		wg.Add(1)
		go func(){
			defer wg.Done()
			for j:=0;j<100;j++{
				counter.Inc()
			}
		}()
	}
	wg.Wait()
	fmt.Println(counter.Value())


}