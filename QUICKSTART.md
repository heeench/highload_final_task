# Быстрый старт

## 1. Локальное тестирование (5 минут)

```bash
# Запуск сервиса и Redis
docker-compose up -d

# Проверка работы
curl http://localhost:8081/health

# Отправка метрики
curl -X POST http://localhost:8081/metrics \
  -H "Content-Type: application/json" \
  -d '{"timestamp": 1234567890, "cpu": 0.5, "rps": 100}'

# Получение аналитики
curl http://localhost:8081/analyze

# Prometheus метрики
curl http://localhost:8081/prometheus
```

## 2. Нагрузочное тестирование

```bash
# Установка Locust
pip install locust

# Запуск теста (500 RPS, 5 минут)
locust -f locustfile.py --host=http://localhost:8081 --users=500 --spawn-rate=50 --headless --run-time 5m

# Или с веб-интерфейсом
locust -f locustfile.py --host=http://localhost:8081
# Откройте http://localhost:8089
```

## 3. Развертывание в Kubernetes (Minikube)

```bash
# Запуск Minikube
minikube start --cpus=2 --memory=4g
minikube addons enable ingress

# Сборка образа
eval $(minikube docker-env)
docker build -t go-service:latest .

# Развертывание
kubectl apply -f k8s/redis-deployment.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/hpa.yaml
kubectl apply -f k8s/ingress.yaml

# Проверка
kubectl get pods
kubectl get hpa
```

## 4. Мониторинг

```bash
# Установка Prometheus и Grafana
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack

# Доступ к Prometheus
kubectl port-forward svc/prometheus-kube-prometheus-prometheus 9090:9090

# Доступ к Grafana
kubectl port-forward svc/prometheus-grafana 3000:80
# Логин: admin, пароль: prom-operator
```

## Проверка метрик

- **RPS**: `rate(http_requests_total[5m])`
- **Latency**: `histogram_quantile(0.95, http_request_duration_seconds_bucket)`
- **Anomaly Rate**: `anomaly_rate`

