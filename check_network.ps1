# Проверка сети: py-service ходит к go-service по имени контейнера.
docker compose up -d --build --wait
$body = '{"customer":"net","lines":[{"name":"x","price":100,"qty":3}]}'
curl.exe -s -X POST http://localhost:8092/orders -H "Content-Type: application/json" -d $body
docker inspect --format "{{.Name}} {{.State.Health.Status}}" $(docker compose ps -q)
curl.exe -s http://localhost:8093/info
