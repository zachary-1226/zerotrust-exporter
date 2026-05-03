# 使用官方 Golang 轻量级镜像作为基础镜像
FROM golang:1.22-alpine

# 安装必要的系统依赖（例如 git）
RUN apk add --no-cache git

# 全局设定工作目录为 /app
WORKDIR /app

# 拷贝 go.mod 和 go.sum 依赖描述文件
COPY go.mod go.sum ./

# 下载并缓存 Go 项目的依赖项
RUN go mod download

# 拷贝当前目录下的所有文件到容器的工作目录中（保留 Git 历史记录等）
COPY . .

# 编译 Go 应用，生成名为 zerotrust-exporter 的二进制可执行文件
RUN go build -o zerotrust-exporter core_server.go

# 暴露项目对外提供服务的 9184 端口
EXPOSE 9184

# 容器启动命令，将服务绑定到 0.0.0.0 并允许使用环境变量传入配置
CMD ["sh", "-c", "./zerotrust-exporter -apikey=${API_KEY} -accountid=${ACCOUNT_ID} -debug=${DEBUG:-false} -devices=${DEVICES:-true} -users=${USERS:-true} -tunnels=${TUNNELS:-true} -dex=${DEX:-true} -interface=${INTERFACE:-0.0.0.0} -port=${PORT:-9184}"]
