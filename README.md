# gisify_json_server

按 YAML 配置把本地 JSON 文件挂成 HTTP GET 接口的桩服务。用于联调时固定返回一份事先写好的响应，不接数据库，也不做鉴权。

- **模块名**: `gisify.com/json_server`
- **Go 版本**: 1.24.4
- **HTTP**: [Fiber](https://github.com/gofiber/fiber) v2

启动后会打印版权横幅，并在 `host:port` 上监听。路由挂在 `server.baseUrl` 下，命中后把对应 JSON 文件原样作为响应体返回，HTTP 状态码取配置里的 `response.code`。

---

## 环境

- Go 1.24.4 及以上
- 可访问配置里写出的 JSON 文件（进程工作目录下的相对路径，或绝对路径）

---

## 目录

```text
gisify_json_server/
├── main.go                  # 入口：读路由、注册 GET、监听
├── demo_config_file.yaml    # 配置示例（程序不直接读这个文件名）
├── go.mod / go.sum
├── config/
│   └── config.go            # 解析 gisify_json_server.yaml
└── utils/
    ├── server.go            # Fiber 实例与中间件
    └── copyright.go         # 启动横幅
```

---

## 配置

程序只读 **`gisify_json_server.yaml`**。把 `demo_config_file.yaml` 复制成这个文件名，放在配置目录下再改。

查找顺序：

1. 启动参数 `-config_path` 指定目录。
2. 未指定时：`go run` 用项目根目录；直接运行编译出的可执行文件时，用该文件所在目录。

```yaml
server:
  host: 127.0.0.1
  port: 7990
  baseUrl: "/api"

routes:
  -
    name: "接口名称"
    url: "/demo/api/uri/1"          # 拼在 baseUrl 后面
    method: "GET"                   # 目前只支持 GET
    response:
      code: 200                     # HTTP 状态码
      data: "./data/demo.json"      # 本地 JSON 文件路径
```

| 字段 | 含义 |
|------|------|
| `server.host` / `server.port` | 监听地址，拼成 `host:port` |
| `server.baseUrl` | 路由前缀，例如 `/api` |
| `routes[].name` | 路由名称，仅用于 Fiber 路由命名 |
| `routes[].url` | 相对 `baseUrl` 的路径 |
| `routes[].method` | 仅 `GET`（大小写不敏感）。其他方法启动时打印错误并跳过该条 |
| `routes[].response.code` | 该接口的 HTTP 状态码 |
| `routes[].response.data` | 要返回的 JSON 文件。相对路径相对进程工作目录 |

JSON 文件必须是一个 JSON 对象（`map`）。文件不存在、读失败或不是合法 JSON 时，控制台打印错误并跳过该路由，**进程仍会启动**。

同一 `url` 配多条时会按配置顺序全部注册，先注册的先生效。

---

## 启动

在项目根目录：

```powershell
Copy-Item demo_config_file.yaml gisify_json_server.yaml
go run .
```

指定配置目录：

```powershell
go run . -config_path D:\conf
```

编译后运行（配置文件默认放在 exe 旁边）：

```powershell
go build -o gisify_json_server.exe .
.\gisify_json_server.exe
.\gisify_json_server.exe -config_path D:\conf
```

看到 `gisify json server listen on: 127.0.0.1:7990` 即已监听。按上面的示例，请求为：

```text
GET http://127.0.0.1:7990/api/demo/api/uri/1
```

响应体是 `response.data` 指向的 JSON，状态码是 `response.code`。响应**不会**再包一层 `{ code, message, data }`。

---

## 鉴权

本服务不校验 Token，也不验签。

每成功注册一条 GET 路由时，会同时注册：

```text
GET {baseUrl}/401
```

该地址固定返回 HTTP 401、纯文本 `未认证`。多条路由会重复注册这一条。

---

## 行为说明

- 路径区分大小写（`CaseSensitive: true`），尾部斜杠不严格区分。
- 中间件：CORS 允许任意来源；ETag；gzip 压缩（压缩中间件注册了两次）；panic 恢复并在 stderr 打栈。
- 请求体上限 4MB。响应头 `Server: gisify`。
- 关闭了 Fiber 默认启动横幅，监听地址由本程序自己打印。

---

## 部署注意

- 把 `gisify_json_server.yaml` 和它引用的 JSON 文件一起放到目标机器。相对路径按**进程工作目录**解析，和 exe 所在目录不是一回事；不确定时写绝对路径，或用 `-config_path` 固定配置目录。
- 改配置或改 JSON 后需要重启进程。路由在启动时读入内存，运行中不会重新加载。
- 只提供 GET。需要 POST / PUT / DELETE 时当前版本会跳过对应路由。
- CORS 为 `*`，且不携带凭证。不要把内网未脱敏的数据文件直接挂到可被外网访问的地址上。
- `.gitignore` 只忽略 `*.exe`。本地配置若含不宜提交的内容，不要把 `gisify_json_server.yaml` 提交进仓库，继续用 `demo_config_file.yaml` 作示例。

---

技术支持 gisify®

Copyright © 2025 MONI(Jinan) InfoTech Co., Ltd. All Rights Reserved.

email: u@moni.xin
