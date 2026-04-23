# 简介
本项目是一个项目模板。利用本项目可以快速创建一个现代化、结构化的后端 go 服务。


# 特性
- 使用 protobuf 定义数据结构（包括ORM数据表结构）及接口，前后端可以共用，极大的减少手写代码量和前后端对接的工作量
- 使用 connectrpc 库，同时支持 http、grpc、connect 协议，客户端可以灵活选择使用的协议
- 使用 vanguard 库，可以将请求协议在 RPC 和 REST 之间无缝转换， 即使客户端无法使用 connectrpc 支持的协议，也可以使用传统的 REST 协议

# 如何使用
1. 将项目 clone 下来后，利用编辑器全局替换功能，将 money-tracker 替换成你自己的项目名称
2. 在 [proto/wsp/native](proto/wsp/native) 里面定义数据结构及接口服务
4. 在 api 目录下实现定义的接口
5. 在 [router.go](server/router.go) 里面注册路由