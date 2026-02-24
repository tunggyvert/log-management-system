APP_NAME=log-management-system

up:
	docker-compose up -d --build

down:
	docker-compose down

logs-api:
	docker-compose logs -f backend

# test-ingest:
# 	python3 samples/post_logs.py
# 	bash samples/send_syslog.sh

clean:
	docker-compose down -v
	rm -rf postgres_data/