.PHONY: backend-build backend-run backend-test backend-seed docker-up docker-down frontend-dev frontend-build

backend-build:
	$(MAKE) -C BackEnd build

backend-run:
	$(MAKE) -C BackEnd run

backend-test:
	$(MAKE) -C BackEnd test

backend-seed:
	$(MAKE) -C BackEnd seed

docker-up:
	$(MAKE) -C BackEnd docker-up

docker-down:
	$(MAKE) -C BackEnd docker-down

frontend-dev:
	cd FrontEnd && npm run dev

frontend-build:
	cd FrontEnd && npm run build
