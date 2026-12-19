# Docker 部署

配置和录像保存在 `/media/docker/bililive-go` 下，已有的 `config.yml` 不会被覆盖。

```sh
mkdir -p /media/docker/bililive-go/videos && \
if [ ! -f /media/docker/bililive-go/config.yml ]; then
  wget -O /media/docker/bililive-go/config.yml.tmp \
    "https://raw.githubusercontent.com/QCEnjoyLL/bililive-go/refs/heads/master/config.example.yml" && \
  mv /media/docker/bililive-go/config.yml.tmp /media/docker/bililive-go/config.yml
fi && \
docker run -d \
  --name bililive-go \
  --restart=always \
  -v /media/docker/bililive-go/config.yml:/etc/bililive-go/config.yml \
  -v /media/docker/bililive-go/videos:/srv/bililive \
  -p 8085:8080 \
  orangeqiu/bililive-go:latest
```

访问 `http://服务器IP:8085` 打开管理页面。默认未开启登录验证，对外开放前请启用 `rpc.auth` 并设置强密码。
