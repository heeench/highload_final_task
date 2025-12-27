.PHONY: build run test docker-build docker-run k8s-deploy k8s-delete clean

# Go commands
build:
	go mod download
	go build -o simple-service .

run:
	go run main.go

test:
	go test -v ./...

# Docker commands
docker-build:
	docker build -t go-service:latest .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down

# Kubernetes commands (для Minikube)
k8s-deploy:
	kubectl apply -f k8s/redis-deployment.yaml
	kubectl apply -f k8s/deployment.yaml
	kubectl apply -f k8s/hpa.yaml
	kubectl apply -f k8s/ingress.yaml

k8s-delete:
	kubectl delete -f k8s/

k8s-status:
	kubectl get pods
	kubectl get services
	kubectl get hpa
	kubectl get ingress

# Load testing
load-test:
	locust -f locustfile.py --host=http://localhost:8081 --users=500 --spawn-rate=50 --headless --run-time 5m

# Cleanup
clean:
	rm -f simple-service
	go clean

