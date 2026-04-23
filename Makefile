test-api:
	cd apps/api && go test ./...

test-web:
	cd apps/web && npm test

dev-api:
	cd apps/api && go run ./cmd/server

dev-web:
	cd apps/web && npm run dev

setup-web:
	cd apps/web && npm install

reset-data:
	sqlite3 apps/api/accounting.db "BEGIN; DELETE FROM import_batch_items; DELETE FROM import_batches; DELETE FROM transactions; DELETE FROM sqlite_sequence WHERE name IN ('import_batch_items','import_batches','transactions'); COMMIT;"

verify:
	cd apps/api && go test ./...
	cd apps/web && npm test
