GO_DIR=services/control-plane
.PHONY: demo build-all test run up down clean

demo: build-all
	cd $(GO_DIR) && go run ./cmd/server &
	sleep 2
	python3 tests/e2e_demo.py || true
	pkill -f "control-plane" || true

build-all:
	cd $(GO_DIR) && go build ./...
	cmake -S services/realtime-cpp -B /tmp/ums-rt -DCMAKE_BUILD_TYPE=Release && cmake --build /tmp/ums-rt -j
	cmake -S agent/linux-agent -B /tmp/ums-linux -DCMAKE_BUILD_TYPE=Release && cmake --build /tmp/ums-linux -j || echo "linux agent needs libsqlite3-dev / libcurl"

test:
	cd $(GO_DIR) && go test ./... -v

run:
	cd $(GO_DIR) && go run ./cmd/server

up:
	docker compose up -d

down:
	docker compose down -v

clean:
	rm -rf /tmp/ums-rt /tmp/ums-linux
