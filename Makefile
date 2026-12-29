.PHONY: setup up down logs ps import-catalog seed seed-catalog check check-importer check-android

setup:
	@test -f .env || cp .env.example .env

up: setup
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

import-catalog: setup
	docker compose up -d postgres migrate
	python3 tools/importer/import_osm.py
	python3 tools/importer/import_curated.py
	python3 tools/importer/import_diagnostic_card.py

# The environment of the API goes to the guard in seeds/00_guard.sql.
API_ENVIRONMENT = $(shell { sed -n 's/^environment: *//p' apps/api/config.yaml; if test -f apps/api/config.local.yaml; then sed -n 's/^environment: *//p' apps/api/config.local.yaml; fi; } | tail -1)
SEED_PSQL = docker compose exec -T postgres sh -c 'PGOPTIONS="-c garage.environment=$(API_ENVIRONMENT)" \
	psql -X -q -1 -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

# Safe to run again: existing rows are not changed.
seed:
	cat apps/api/seeds/*.sql | $(SEED_PSQL)
	docker compose exec -T api rebuild-search -config /etc/garage/config.yaml
	$(SEED_PSQL) < apps/api/seeds/finish/report.sql

# About 230 more services with busy calendars, to try search by hand. Run make seed first.
seed-catalog:
	cat apps/api/seeds/00_guard.sql apps/api/seeds/catalog/services.sql | $(SEED_PSQL)
	docker compose exec -T api rebuild-search -config /etc/garage/config.yaml

check-importer:
	python3 -m unittest discover -s tools/importer/tests -v

check:
	docker compose config --quiet
	cd apps/api && go vet ./... && go test ./... && go build ./...
	cd apps/web && npm run lint && npm run build
	cd apps/admin && npm run lint && npm run build

check-android:
	cd apps/android && ./gradlew testDebugUnitTest lintDebug assembleDebug
