
# Client Epp
- InsecureSkipVerify: true maka ssl certificate server tidak akan di validasi di sisi client. jika bernilai false client harus menambahkan public.pem server di RootCA di TlsConfig
- jika server menganggap client tidak membawa ssl maka:
  - client certificate tidak di load ke TLSConfig{}
  - certificate chain tidak sesuai dengan CA yang di server atau certificate tidak di load di server tls, saat epp server initialisasi TLS connection di perlu juga me load ssl client yang di perbolehkan connect