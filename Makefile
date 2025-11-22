.PHONY: generate_sertificate

help: 
	@echo generate_sertificate: Генерация временного самописного TLS-сертификата

generate_sertificate:
	openssl req -x509 -nodes -days 365 -newkey rsa:4096 -keyout reverse-proxy/certs/privkey.pem -out reverse-proxy/certs/fullchain.pem -subj "/CN=primetop.local"