今日学习map，函数值，闭包
哈希表新建元素后面要加逗号
strings.Fields用于切词
读文件：`data, err := os.ReadFile("sample.txt")` 一次返回两个值，data 是文件内容（[]byte），err 出错时不为 nil。出错先打印再 return 停下，没出错才继续。string(data) 把字节转成字符串。
函数可以被传递
