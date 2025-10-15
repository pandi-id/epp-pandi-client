
# Check
```
openssl s_client -connect localhost:700 -servername localhost -showcerts -verify_return_error    

#
openssl s_client -connect localhost:700 -servername localhost -showcerts -verify_return_error -cert  ssl-certs/localhost.crt -key ssl-certs/localhost.key

openssl s_client -connect localhost:700 -cert ssl-certs/localhost.crt -key ssl-certs/localhost.key

```