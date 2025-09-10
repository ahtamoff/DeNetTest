compose-up:
	docker-compose --env-file ./internal/config/envs/local.env --file ./deployments/docker-compose.local.yml -p denet up --build --force-recreate --no-deps -d
compose-down:
	docker-compose --env-file ./internal/config/envs/local.env --file ./deployments/docker-compose.local.yml -p denet down
run-app:
	go run ./cmd/rest/main.go