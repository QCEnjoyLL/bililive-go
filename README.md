```sh
docker run -d --name bililive-go --restart unless-stopped -p 127.0.0.1:8080:8080 -v bililive-go-config:/etc/bililive-go -v bililive-go-videos:/srv/bililive orangeqiu/bililive-go:latest
```
