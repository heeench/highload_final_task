#!/bin/bash

# Скрипт для локального тестирования сервиса

echo "Starting local test..."

# Запуск docker-compose
echo "Starting Docker Compose..."
docker-compose up -d

# Ждем готовности сервиса
echo "Waiting for service to be ready..."
sleep 5

# Проверка health
echo "Checking health endpoint..."
curl -f http://localhost:8080/health || exit 1

# Отправка тестовых метрик
echo "Sending test metrics..."
for i in {1..10}; do
    timestamp=$(date +%s)
    cpu=$(awk "BEGIN {print rand()}")
    rps=$((100 + RANDOM % 900))
    
    curl -X POST http://localhost:8080/metrics \
        -H "Content-Type: application/json" \
        -d "{\"timestamp\": $timestamp, \"cpu\": $cpu, \"rps\": $rps}" \
        -s -o /dev/null
    
    sleep 0.1
done

# Проверка аналитики
echo "Checking analytics..."
curl -s http://localhost:8080/analyze | jq .

# Проверка Prometheus метрик
echo "Checking Prometheus metrics..."
curl -s http://localhost:8080/prometheus | grep -q "http_requests_total" && echo "✓ Prometheus metrics available"

echo "Test completed!"

