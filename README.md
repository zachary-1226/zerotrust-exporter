# zerotrust-exporter

这是一个用于收集和导出 Cloudflare Zero Trust 指标的本地服务，可将数据暴露给 Prometheus。

## 如何运行

你可以通过以下命令在本地启动该项目：

```bash
go run core_server.go -apikey="YOUR_CLOUDFLARE_API_KEY" -accountid="YOUR_CLOUDFLARE_ACCOUNT_ID"
```
