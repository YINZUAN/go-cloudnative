# Day 13 测试、benchmark、go mod

- 测试文件 _test.go，函数 Test 开头，参数 *testing.T，go test -v 跑
- 表驱动：用例放切片里循环跑，加用例只加一行
  例：TestAdd 三行表 {1,2,3} {0,0,0} {-1,1,0}
- t.Errorf 带 f 才是格式化，%d 整数 %v 万能；故意改错看过 FAIL
  例：add(1,2) =3, want 4
- 测 error 用 wantErr 布尔字段，err 本身塞不进表
  例：divide(10,0) wantErr true
- t.Run 子测试，每个用例单独显示 PASS/FAIL
  例：TestCountLevels/normal、/empty
- map 不能 != 比较，用 reflect.DeepEqual
- Benchmark 开头、*testing.B、b.N 循环；-benchmem 看分配
  例：+= 拼接比 strings.Builder 慢且分配多
- go test -cover 看覆盖率；go mod tidy 整理依赖