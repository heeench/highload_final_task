from locust import HttpUser, task, between
import random
import time

class MetricsUser(HttpUser):
    wait_time = between(0.1, 0.2)  # 500 RPS примерно
    
    @task(10)
    def send_metric(self):
        """Отправка метрик - основной эндпоинт"""
        timestamp = int(time.time())
        cpu = random.uniform(0.1, 0.9)
        rps = random.uniform(100, 1000)
        
        # Иногда добавляем аномалии (высокий RPS)
        if random.random() < 0.1:  # 10% аномалий
            rps = random.uniform(2000, 5000)
        
        payload = {
            "timestamp": timestamp,
            "cpu": cpu,
            "rps": rps
        }
        
        with self.client.post("/metrics", json=payload, catch_response=True) as response:
            if response.status_code == 200:
                response.success()
            else:
                response.failure(f"Got status code {response.status_code}")
    
    @task(1)
    def get_analyze(self):
        """Получение аналитики"""
        self.client.get("/analyze")
    
    @task(1)
    def get_health(self):
        """Health check"""
        self.client.get("/health")

