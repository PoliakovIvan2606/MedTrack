run:
	go run app/cmd/app.go

swag:
	swag init -g app/cmd/app.go -o ./docs

psql:
	psql -h localhost -p 5432 -U postgres -d medods -f migrations/00001_init.down.sql
	psql -h localhost -p 5432 -U postgres -d medods -f migrations/00001_init.up.sql