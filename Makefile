
run: build
	./build/iexplain


build: clean
	mkdir build
	go build -o build/iexplain cmd/iexplain/main.go

clean:
	rm -rf build

.PHONY: run build clean-build clean
