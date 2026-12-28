context 是全行业通用的停工协议：信号沿调用链往下传，手动取消和超时同一套写法
WithCancel 返回 ctx 和 cancel：ctx 给 worker 听信号，cancel 是 main 手里的按钮
  例：main 睡 1 秒按 cancel，worker 打印 worker stopped
取消是协作式的：goroutine 不能硬杀，worker 在 select 检查点自己停
  例：worker 每 200ms 回到 select，working 分支不 return 继续转，
      stopped 分支必须 return，否则无限打印 stopped
done channel 是回信：cancel 只喊不等，main 用 <-done 等 worker 真退出
  例：没回信 main 先结束，程序退出，worker 被杀
WithTimeout 到点自动按按钮，ctx.Err() 说明原因
  例：任务睡 2 秒、超时 500ms，打印 context deadline exceeded；
      任务 200ms 完成、超时 1 秒，打印 result: ok
result channel 带缓冲 1：超时后没人收，goroutine 发完能退出，不泄漏
广播：cancel 关闭 Done channel，三个 worker 同时收到
  例：一个按钮停三个，WaitGroup 等全部销账后打印 all stopped
case 值要用才接：case r := <-result 接值打印，case <-ctx.Done() 只要信号丢弃值