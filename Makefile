
run:
	go run cmd/iexplain/main.go


build:
	mkdir build
	go build -o build/iexplain cmd/iexplain/main.go

clean-build: clean build

clean:
	rm -rf build

.PHONY: run build clean-build clean
