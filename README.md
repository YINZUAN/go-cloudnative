# go-cloudnative

从零学习 Go 与云原生的公开记录。目标：2027 年夏季进入云原生 / Kubernetes 平台 / AI 平台方向实习。

A public learning log: Go from scratch, on the way to cloud-native and AI platform engineering.

## 路线 Roadmap

- [ ] Go 核心：语法、结构体、接口、并发（2026-12-16 – 12-29）
- [ ] 后端基础：HTTP、Gin、MySQL、Redis、JWT（12-30 – 2027-01-05）
- [ ] Linux + Docker（01-06 – 01-12）
- [ ] Kubernetes：kind、HPA、Prometheus / Grafana（01-13 – 01-26）
- [ ] 旗舰项目：Agent 会话感知的 LLM 服务调度 Operator（01-27 – 02-09，独立仓库）

## 进度 Progress

- `day01/` — WSL2 + Go 1.27.5 环境搭建，第一个 Go 程序
- `day02/` — A Tour of Go 基础部分练习：包、函数、变量、类型、常量
- `day03/` — A Tour of Go 流程控制练习 + 猜数字游戏
- `day04/` — 指针、结构体、数组与 slice，5 组练习
- `day05/` — map、函数值、闭包，词频统计小项目
- `day06/` — 方法、接口、错误处理，词频统计加 error 返回
- `day07/` — 泛型、strings、strconv，日志行解析 parseLog
- `day08/` — 周项目：命令行日志分析器 v1，读文件、解析、计数、报告
- `day09/` — 并发入门：goroutine、channel、缓冲、range+close，三个工人算平方
- `day10/` — select 与超时：time.After、default、关闭后逗号-ok，工人汇总带超时
- `day11/` — sync 包：WaitGroup、Mutex、Once，数据竞态与 race detector
- `day12/` — context 取消与超时：WithCancel、WithTimeout、广播停工
- `day13/` — 测试与 benchmark：表驱动、t.Run 子测试、覆盖率、go mod
- `day14/` — 周项目：并发任务池，worker pool、排序、错误处理、计时对比、race 测试
- 每天一个文件夹，当天代码当天提交；算法题在单独的 `leetcode-go` 仓库（12-18 起）

## 环境 Environment

Windows + WSL2 (Ubuntu) · Go 1.27.5 · VS Code (WSL)
