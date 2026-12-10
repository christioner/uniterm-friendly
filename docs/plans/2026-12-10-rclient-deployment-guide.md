# RustDesk Web 客户端（rclient）部署指南

## 架构

```text
uniTerm (内嵌浏览器标签)
  └─ iframe → rclient Web (Nginx 静态站)
                └─ WebSocket → rclient Gateway (Node.js)
                                  ├─ HBBS WebSocket :21118 (ID/注册)
                                  └─ HBBR WebSocket :21119 (中继)
```

rclient 是 MIT 许可的开源 RustDesk Web 客户端：
https://github.com/linkzy/rustdesk-custom-web-client

## 前提条件

- 一台可运行 Docker 的服务器（可与 RustDesk 中继服务器同机）。
- RustDesk 中继服务器的 21118 / 21119 端口对外开放（已确认 112.74.171.18 均可达）。
- 一个 HTTPS 域名或反向代理（浏览器 WebCodecs 要求安全上下文，localhost 除外）。

## 部署步骤

### 1. 准备环境变量

在服务器上创建目录并写入 `.env`：

```bash
mkdir -p /opt/rclient && cd /opt/rclient
cat > .env <<'EOF'
HBBS_HOST=112.74.171.18
HBBS_WS_PORT=21118
HBBR_HOST=112.74.171.18
HBBR_WS_PORT=21119
SERVER_KEY=GBdHxFbtJtBGUNCPbDXmST7vgZ6oNet8Up94yvSK5vs=
WEB_PORT=8080
EOF
```

### 2. 启动容器

```bash
# 下载生产 compose 文件
curl -L -o docker-compose.prod.yml \
  https://raw.githubusercontent.com/linkzy/rustdesk-custom-web-client/main/docker-compose.prod.yml

# 启动
docker compose -f docker-compose.prod.yml up -d
```

验证：

```bash
docker compose -f docker-compose.prod.yml ps
curl -s http://localhost:8080/ | head -5
```

### 3. 配置 HTTPS 反向代理（Nginx 示例）

```nginx
server {
    listen 443 ssl;
    server_name rclient.example.com;

    ssl_certificate     /etc/letsencrypt/live/rclient.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/rclient.example.com/privkey.pem;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

WebSocket 升级头是必须的，rclient gateway 通过 `/ws` 与浏览器通信。

### 4. 在 uniTerm 中配置

新建 RustDesk 连接：

- 启动方式：选择「内嵌 Web 客户端」
- rclient Web 地址：`https://rclient.example.com`
- RustDesk ID：目标设备 ID
- 保存后连接，uniTerm 会在标签页内打开 rclient

rclient 页面的中继服务器和 Key 已由 gateway 环境变量预配，只需输入目标 ID 和密码。

## 两种模式对比

| | 外部程序模式 | 内嵌 Web 模式 |
|---|---|---|
| 渲染 | 独立 rustdesk.exe 窗口 | uniTerm 标签页内 iframe |
| 中继配置 | 每条连接可单独配置 | gateway 部署时统一配置 |
| 密码 | 客户端可能提示输入 | rclient 表单输入 |
| 视频编解码 | 原生 Flutter | 浏览器 WebCodecs |
| 部署要求 | 本机安装 RustDesk | 服务器部署 rclient |
| 剪贴板/文件传输 | 完整支持 | 当前版本暂不支持 |

## 故障排查

- 页面空白：确认 HTTPS 有效，WebCodecs 不支持 HTTP 非 localhost。
- 提示机器离线：确认目标设备的 ID 服务器和 Key 与 rclient gateway 配置一致。
- 卡在 waiting for image：检查 21117/21119 端口可达性。
- Gateway 日志：`docker compose logs -f gateway`
