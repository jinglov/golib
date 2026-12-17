# golib

`golib` 是一个 Go 通用工具库，包含命令服务、远程 pprof、数据库驱动、日志和常用工具。仓库目前没有 `go.mod`，代码依赖旧版 GOPATH 项目布局；使用前需要按项目原有依赖环境配置构建。

## 目录

| 包/目录 | 内容 |
| --- | --- |
| `cmdservice` | TCP/Unix socket 命令服务及客户端。支持注册命令处理函数、发送请求并接收响应。内置 `ping` 命令（响应 `pong`）。 |
| `cmdpprof` | 在 `cmdservice` 上封装 CPU、heap、block、goroutine、threadcreate 等 pprof 数据采集。客户端是交互式命令行工具。 |
| `driver` | MySQL（xorm）和 Redis（redigo）连接注册及获取封装。 |
| `logger` | 分级日志，支持控制台输出和按级别写文件。 |
| `utils` | 数字/日期转换、MD5、文件与压缩操作、命令执行、HTTP JSON 请求、随机字节等工具。 |
| `demo` | 命令服务和 pprof 的演示程序。 |

## 命令服务基本用法

服务端先初始化、注册命令，再启动监听：

```go
cmdservice.NewService("tcp", ":9000")
_ = cmdservice.ServerHandler(2, "hello", func(params []byte) []byte {
    return append([]byte("hello "), params...)
})
if err := cmdservice.Start(); err != nil {
    // 处理监听错误
}
```

客户端连接后注册命令名与 ID 的映射，再发送请求：

```go
if err := cmdservice.NewClient("tcp", "127.0.0.1:9000"); err != nil {
    // 处理连接错误
}
defer cmdservice.Close()
_ = cmdservice.ClientHandler(2, "hello")
response, err := cmdservice.Send("hello", []byte("world"))
```

协议帧为 `命令ID(1字节) + 请求长度(大端 uint16) + 请求内容`；响应为 `响应长度(大端 uint32) + 响应内容`。请求内容长度上限为 65535 字节，响应长度字段最大可表示约 4 GiB；客户端 `Send` 默认最多接收 256 MiB，超限会关闭连接。请求和响应长度字段不对称，因此客户端与服务端必须使用相同协议版本；不兼容旧版响应格式。客户端及服务端采用包级单例，适合简单场景，不支持同时创建多个独立实例。

## pprof

服务端调用 `cmdpprof.NewPprofServer(network, address)`；客户端调用 `cmdpprof.NewCmdClient(network, address)` 后按交互提示选择 profile 并保存文件。CPU profile 默认采集 60 秒；客户端可输入采样秒数。此功能应仅暴露在可信网络中，因为连接者能够触发性能数据采集。

## 数据驱动与日志

`driver.RegisterMysql` / `driver.GetMysql` 用名称注册和获取 xorm Engine；`driver.RegisterRedis` / `driver.GetRedis` 用数据库编号注册和获取 redigo 连接。使用前需在构建环境中提供对应依赖及数据库配置。

`logger` 可用 `SetLevel` 设置级别，`SetLogFile` 配置日志文件，`DisableConsole` / `EnableConsole` 控制控制台输出。具体参数及返回值以各包 API 为准。

## 注意事项

- `cmdservice` 的网络参数由 Go `net` 包解释，常见值为 `tcp`、`unix`。
- 服务端命令 ID 与客户端命令名映射需由调用方保持一致。
- `utils` 中若干转换函数遇到非法输入时返回零值；需要区分非法值时，请调用方自行校验。
- `demo` 和测试代码可作为进一步了解各模块的参考。
