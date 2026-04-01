tidy:
	cd src/public && go mod tidy
	cd src/core && go mod tidy
	cd src/adapter && go mod tidy


swagger:
	cd src/public && swag init --parseDependency --parseDepth=3

test:
	cd src/public && go test ./...

upgrade-asynq:
	cd src/public && go get github.com/hibiken/asynq@master github.com/hibiken/asynq/x@master github.com/hibiken/asynq/tools@master
	cd src/core && go get github.com/hibiken/asynq@master github.com/hibiken/asynq/x@master github.com/hibiken/asynq/tools@master
	cd src/adapter && go get github.com/hibiken/asynq@master github.com/hibiken/asynq/x@master github.com/hibiken/asynq/tools@master

	cd src/public && go mod tidy
	cd src/core && go mod tidy
	cd src/adapter && go mod tidy

public:
	docker build \
		-t dungvmbraly/optima-enduser-backend-public:latest \
		--build-arg="BUILD_MODULE=public" \
		-f ./docker/Dockerfile \
		. && \
		docker push dungvmbraly/optima-enduser-backend-public:latest

public_prod:
	docker build \
    		-t dungvmbraly/optima-enduser-backend-public:1.0.17 \
    		--build-arg="BUILD_MODULE=public" \
    		-f ./docker/Dockerfile \
    		. && \
    		docker push dungvmbraly/optima-enduser-backend-public:1.0.17
