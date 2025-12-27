# Highload Go Service

Высоконагруженный сервис на Go для приема метрик, аналитики и детекции аномалий.

## Возможности

- HTTP-эндпоинты для приема метрик (JSON: timestamp, CPU, RPS)
- Кэширование в Redis
- Аналитика: rolling average для прогноза (окно 50 событий)
- Детекция аномалий: z-score (threshold=2, окно 50 событий)
- Prometheus метрики (RPS, latency, anomaly_rate)
- Горизонтальное масштабирование (HPA) в Kubernetes
- Мониторинг через Prometheus и Grafana

## Структура проекта

```
.
├── main.go              # Основной сервис
├── go.mod               # Go зависимости
├── Dockerfile           # Docker образ
├── docker-compose.yml   # Локальное тестирование
├── k8s/                 # Kubernetes манифесты
│   ├── deployment.yaml
│   ├── redis-deployment.yaml
│   ├── hpa.yaml
│   ├── ingress.yaml
│   └── prometheus-config.yaml
├── locustfile.py        # Скрипт для нагрузочного тестирования
└── README.md
```

## Быстрый старт

### Локальное тестирование

1. Запустите Redis и сервис:
```bash
docker-compose up -d
```

2. Отправьте метрику:
```bash
curl -X POST http://localhost:8081/metrics \
  -H "Content-Type: application/json" \
  -d '{"timestamp": 1234567890, "cpu": 0.5, "rps": 100}'
```

3. Получите аналитику:
```bash
curl http://localhost:8081/analyze
```

4. Проверьте Prometheus метрики:
```bash
curl http://localhost:8081/prometheus
```

### Нагрузочное тестирование с Locust

1. Установите Locust:
```bash
pip install locust
```

2. Запустите тест (500 RPS):
```bash
locust -f locustfile.py --host=http://localhost:8081 --users=500 --spawn-rate=50
```

Откройте http://localhost:8089 в браузере для веб-интерфейса Locust.

### Развертывание в Kubernetes

#### Локально (Minikube)

1. Запустите Minikube:
```bash
minikube start --cpus=2 --memory=4g
```

2. Включите Ingress:
```bash
minikube addons enable ingress
```

3. Соберите Docker образ:
```bash
eval $(minikube docker-env)
docker build -t go-service:latest .
```

4. Разверните Redis (через Helm):
```bash
helm repo add bitnami https://charts.bitnami.com/bitnami
helm install redis bitnami/redis
```

Или используйте манифест:
```bash
kubectl apply -f k8s/redis-deployment.yaml
```

5. Разверните сервис:
```bash
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/hpa.yaml
kubectl apply -f k8s/ingress.yaml
```

6. Проверьте статус:
```bash
kubectl get pods
kubectl get hpa
kubectl get ingress
```

#### Онлайн (Killercoda)

1. Запустите K8s-кластер через браузер в Killercoda
2. Загрузите файлы проекта
3. Выполните команды из раздела "Локально (Minikube)"

#### Yandex.Cloud (Managed Kubernetes)

1. Создайте кластер (2 ноды, t3.small)
2. Настройте kubectl:
```bash
yc managed-kubernetes cluster get-credentials --id <cluster-id>
```

3. Загрузите образ в Container Registry:
```bash
docker build -t cr.yandex/<registry-id>/go-service:latest .
docker push cr.yandex/<registry-id>/go-service:latest
```

4. Обновите `k8s/deployment.yaml` с правильным образом
5. Разверните как в разделе "Локально"

### Мониторинг

#### Prometheus

1. Установите Prometheus через Helm:
```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack
```

2. Настройте ServiceMonitor для go-service (опционально)

3. Получите доступ к Prometheus:
```bash
kubectl port-forward svc/prometheus-kube-prometheus-prometheus 9090:9090
```

#### Grafana

1. Получите доступ к Grafana:
```bash
kubectl port-forward svc/prometheus-grafana 3000:80
```

2. Логин: `admin`, пароль: `prom-operator` (по умолчанию)

3. Создайте дашборды:
   - RPS: `rate(http_requests_total[5m])`
   - Latency: `histogram_quantile(0.95, http_request_duration_seconds_bucket)`
   - Anomaly Rate: `anomaly_rate`

#### Alertmanager

Настройте оповещения на аномалии:
```yaml
groups:
  - name: anomalies
    rules:
      - alert: HighAnomalyRate
        expr: rate(anomalies_detected_total[1m]) > 5
        for: 1m
        annotations:
          summary: "High anomaly rate detected"
```

### Профилирование и оптимизация

1. Включите pprof в коде (уже добавлено в `/debug/pprof`)
2. Запустите профилирование:
```bash
go tool pprof http://localhost:8080/debug/pprof/profile
```

3. Оптимизируйте Redis:
   - Настройте eviction policy (уже настроено: `allkeys-lru`)
   - Мониторьте использование памяти

## API Эндпоинты

- `POST /metrics` - Прием метрик (JSON: timestamp, cpu, rps)
- `GET /analyze` - Получение аналитики (прогноз, anomaly_rate)
- `GET /prometheus` - Prometheus метрики
- `GET /health` - Health check

## Требования

- Go 1.22+
- Docker
- Kubernetes (Minikube/Kind/Killercoda/Yandex.Cloud)
- Helm (для Redis и Prometheus)
- Locust (для нагрузочного тестирования)

## Тестирование

### Проверка точности прогноза (> 70%)

1. Запустите сервис
2. Отправьте синтетические данные через Locust
3. Проверьте `/analyze` - prediction должен быть близок к среднему RPS

### Проверка детекции аномалий (false positive < 10%)

1. Отправьте нормальные метрики (RPS: 100-1000)
2. Отправьте аномальные метрики (RPS: 2000-5000) - 10% от общего трафика
3. Проверьте `anomaly_rate` - должен быть близок к 10%

## Производительность

- Целевая нагрузка: 500 RPS
- Latency: < 50 мс
- Авто-масштабирование: 2-5 реплик (HPA на CPU > 70%)

