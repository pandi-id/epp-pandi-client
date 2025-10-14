

```sh
ghostunnel server \
  --listen 127.0.0.1:4443 \
  --target 127.0.0.1:80 \
  --cert /ca/ca.pem \
  --key /ca/ca.pem \
  --cacert ca.pem 
```