#!/bin/sh
# Ждем пока Connect поднимется
echo "Waiting for Kafka Connect to start..."
while ! curl -s http://localhost:8083/connectors >/dev/null; do
  sleep 5
done
echo "Kafka Connect is up!"

# Регистрируем все коннекторы из ./connectors/*.json
for file in /connectors/*.json; do
  name=$(jq -r .name "$file")
  echo "Registering connector: $name"
  curl -s -X POST -H "Content-Type: application/json" --data @"$file" http://localhost:8083/connectors || \
  curl -s -X PUT -H "Content-Type: application/json" --data @"$file" http://localhost:8083/connectors/$name/config
done

echo "Регистрируем..."
curl -X POST -H "Content-Type: application/json" --data @"/connectors/register-postgres.json" http://localhost:8083/connectors
echo "Готово"
