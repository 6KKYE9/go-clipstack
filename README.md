# go-clipstack

剪贴板栈管理器。LIFO 栈结构，JSON 持久化，支持容量限制。

## 用法

```
go-clipstack -push "一段文字"         # 压入
go-clipstack -pop                     # 弹出栈顶
go-clipstack -peek                    # 只看不弹
go-clipstack -list                    # 列出全部
go-clipstack -clear                   # 清空
go-clipstack -max 100                 # 设最大容量
```
