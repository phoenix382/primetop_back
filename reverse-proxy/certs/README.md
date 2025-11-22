# Certificates

Place your TLS certificate (`fullchain.pem`) and private key (`privkey.pem`) in this directory.

For a temporary self-signed certificate you can run:

```powershell
mkdir -Force reverse-proxy\certs
openssl req -x509 -nodes -days 365 \`
  -newkey rsa:4096 \`
  -keyout reverse-proxy/certs/privkey.pem \`
  -out reverse-proxy/certs/fullchain.pem \`
  -subj "/CN=primetop.local"
```

Replace the subject with your domain when using a trusted certificate.
