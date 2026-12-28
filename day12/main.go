package main
import (
	"fmt"
	"context"
	"time"
	"sync"

)





func main(){
	//手动喊停
	/*ctx, cancel := context.WithCancel(context.Background())
	done:= make(chan struct{})
	go func(){
		defer close(done)
		for {
			select{
			case <- ctx.Done():
				fmt.Println("worker stopped")
				return
			case <- time.After(200*time.Millisecond):
				fmt.Println("working")
			}
		}
	}()
	time.Sleep(1*time.Second)
	cancel()
	<-done
	fmt.Println("main done")  */


	//超时自动喊停
	/*ctx, cancel := context.WithTimeout(context.Background(),500*time.Millisecond)
	result:= make(chan string,1)
	defer cancel()
	go func(){
		time.Sleep(2*time.Second)
		result <- "done"
	}()

	select{
	case r := <- result:
		fmt.Println(r)
	case <- ctx.Done():
		fmt.Println(ctx.Err())
	}  */



	//一个信号叫停三个工人
	/*ctx, cancel := context.WithCancel(context.Background())  //相当于老板把ctx交给工人，工人调用ctx.Done(),盯着c.done,老板留着cancel，调cancel，关的是同一个c.done
	var wg sync.WaitGroup
	for i:=1;i<=3;i++{
		wg.Add(1)     //每次进入循环自动加一
		go func(n int){
			defer wg.Done()
			for{
				select{
				case<-ctx.Done():     cancel一说话，三个人同时stop
					fmt.Println("worker",n,"stopped")
					return
				case<-time.After(200*time.Millisecond):
					fmt.Println("worker",n,"working")
				}
			}
		}(i)
	}
	time.Sleep(700*time.Millisecond)
	cancel()    //700一到，自动调用
	wg.Wait()    //wait（）在这里盯着数字变成0，才继续
	fmt.Println("all stopped")  */



	//任务赶在超时前完成
	/*ctx,cancel := context.WithTimeout(context.Background(),1*time.Second)
	defer cancel()
	result:=make(chan string,1)
	go func(){
		time.Sleep(200*time.Millisecond)
		result<-"ok"
	}()
	select{
	case r:= <-result: 
		fmt.Println("result:",r)
	case<-ctx.Done():
		fmt.Println(ctx.Err())
	}  */


}
