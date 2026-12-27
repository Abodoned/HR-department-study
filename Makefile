service-run: 
	go run main.go
run-http-app:
	docker run -p 9091:9091 -d study-company