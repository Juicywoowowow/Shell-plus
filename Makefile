.PHONY: build clean

build:
	@mkdir -p build
	go build -o build/spp ./src

clean:
	rm -rf build/*
