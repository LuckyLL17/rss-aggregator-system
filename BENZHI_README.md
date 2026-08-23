# rss-aggregator-system

项目用途：RSS 订阅源聚合与邮件推送服务。基于 Go 编写的纯后端服务，定时抓取用户订阅的 RSS/Atom 源，检测新内容，并通过邮件推送给订阅者。同时附带一个轻量的 HTML 管理控制台。项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run .
go test ./...
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
