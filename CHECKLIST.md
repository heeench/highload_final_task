# Чеклист выполнения проекта

## ✅ Этап 1: Подготовка инфраструктуры и разработка сервиса на Go

- [x] Go 1.22+ проект инициализирован
- [x] HTTP-эндпоинты реализованы:
  - [x] `POST /metrics` - прием метрик (JSON: timestamp, CPU, RPS)
  - [x] `GET /analyze` - получение аналитики
  - [x] `GET /prometheus` - Prometheus метрики
  - [x] `GET /health` - health check
- [x] Redis интеграция для кэширования метрик
- [x] Аналитика реализована:
  - [x] Rolling average для прогноза (окно 50 событий)
  - [x] Z-score для детекции аномалий (threshold=2, окно 50 событий)
- [x] Goroutines и channels для обработки метрик
- [x] Dockerfile создан (< 300MB)
- [x] docker-compose.yml для локального тестирования
- [x] Locust скрипт для нагрузочного тестирования (500 RPS)

## ✅ Этап 2: Контейнеризация и развертывание в Kubernetes

- [x] Dockerfile оптимизирован (multi-stage build)
- [x] Kubernetes манифесты созданы:
  - [x] Deployment для Go-сервиса (2 реплики)
  - [x] Deployment для Redis
  - [x] Service для обоих сервисов
  - [x] HPA (minReplicas=2, maxReplicas=5, CPU > 70%)
  - [x] Ingress (NGINX) для /metrics, /analyze, /prometheus
- [x] Конфигурация для Helm (Redis: bitnami/redis)

## ✅ Этап 3: Мониторинг и оптимизация

- [x] Prometheus метрики экспортированы:
  - [x] `http_requests_total` - счетчик RPS
  - [x] `http_request_duration_seconds` - гистограмма latency
  - [x] `anomalies_detected_total` - счетчик аномалий
  - [x] `anomaly_rate` - gauge для rate аномалий
- [x] ServiceMonitor для Prometheus
- [x] PrometheusRule для Alertmanager:
  - [x] Оповещение на высокий rate аномалий (> 5/мин)
  - [x] Оповещение на высокую latency (> 50 мс)
  - [x] Оповещение на недоступность сервиса
- [x] Grafana dashboard конфигурация
- [x] pprof интегрирован (через net/http/pprof)
- [x] Redis eviction policy настроен (allkeys-lru)

## 📋 Инструкции по тестированию

### Локальное тестирование
```bash
docker-compose up -d
curl http://localhost:8080/health
```

### Нагрузочное тестирование
```bash
locust -f locustfile.py --host=http://localhost:8080 --users=500 --spawn-rate=50 --headless --run-time 5m
```

### Проверка точности прогноза (> 70%)
1. Запустите сервис
2. Отправьте синтетические данные через Locust
3. Проверьте `/analyze` - prediction должен быть близок к среднему RPS

### Проверка детекции аномалий (false positive < 10%)
1. Отправьте нормальные метрики (RPS: 100-1000)
2. Отправьте аномальные метрики (RPS: 2000-5000) - 10% от общего трафика
3. Проверьте `anomaly_rate` - должен быть близок к 10%

### Развертывание в Kubernetes
```bash
minikube start --cpus=2 --memory=4g
minikube addons enable ingress
eval $(minikube docker-env)
docker build -t go-service:latest .
kubectl apply -f k8s/
```

### Мониторинг
```bash
# Prometheus
helm install prometheus prometheus-community/kube-prometheus-stack
kubectl port-forward svc/prometheus-kube-prometheus-prometheus 9090:9090

# Grafana
kubectl port-forward svc/prometheus-grafana 3000:80
```

## 🎯 Целевые метрики

- ✅ Нагрузка: 500 RPS
- ✅ Latency: < 50 мс
- ✅ Авто-масштабирование: 2-5 реплик (HPA на CPU > 70%)
- ✅ Точность прогноза: > 70%
- ✅ False positive rate: < 10%

