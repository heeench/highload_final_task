#!/bin/bash

# Скрипт для тестирования API

BASE_URL="${1:-http://localhost:8080}"

echo "Testing Go Service API at $BASE_URL"
echo "======================================"

# Health check
echo -e "\n1. Health Check:"
curl -s "$BASE_URL/health" | jq .
echo ""

# Отправка нормальных метрик
echo "2. Sending normal metrics (RPS: 100-1000)..."
for i in {1..20}; do
    timestamp=$(date +%s)
    cpu=$(awk "BEGIN {print 0.1 + rand() * 0.8}")
    rps=$((100 + RANDOM % 900))
    
    curl -s -X POST "$BASE_URL/metrics" \
        -H "Content-Type: application/json" \
        -d "{\"timestamp\": $timestamp, \"cpu\": $cpu, \"rps\": $rps}" \
        > /dev/null
    
    echo -n "."
    sleep 0.1
done
echo " Done"

# Отправка аномальных метрик (10%)
echo -e "\n3. Sending anomaly metrics (RPS: 2000-5000)..."
for i in {1..5}; do
    timestamp=$(date +%s)
    cpu=$(awk "BEGIN {print 0.1 + rand() * 0.8}")
    rps=$((2000 + RANDOM % 3000))
    
    curl -s -X POST "$BASE_URL/metrics" \
        -H "Content-Type: application/json" \
        -d "{\"timestamp\": $timestamp, \"cpu\": $cpu, \"rps\": $rps}" \
        > /dev/null
    
    echo -n "."
    sleep 0.1
done
echo " Done"

# Получение аналитики
echo -e "\n4. Analytics:"
curl -s "$BASE_URL/analyze" | jq .
echo ""

# Prometheus метрики (первые 20 строк)
echo "5. Prometheus metrics (first 20 lines):"
curl -s "$BASE_URL/prometheus" | head -20
echo ""

echo "======================================"
echo "Test completed!"

