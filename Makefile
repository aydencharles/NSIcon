.PHONY: all cli gui mac test
all: cli gui

cli:
	mkdir -p bin
	go build -o bin/nsicon ./cmd/nsicon

gui:
	mkdir -p bin
	cd cmd/nsicon-gui && go build -o ../../bin/nsicon-gui .

bin/NSIcon.icns: cmd/nsicon-gui/assets/nsicon.svg Makefile
	mkdir -p bin/NSIcon.iconset
	@set -e; for size in 16 32 128 256 512; do \
		base=bin/NSIcon.iconset/icon_$${size}x$${size}; \
		retina=$$((size * 2)); \
		sips -s format png -z $$size $$size "$<" --out "$$base.png" >/dev/null; \
		sips -s format png -z $$retina $$retina "$<" --out "$$base@2x.png" >/dev/null; \
	done
	iconutil -c icns bin/NSIcon.iconset -o "$@"

mac: gui bin/NSIcon.icns
	mkdir -p bin/NSIcon.app/Contents/MacOS bin/NSIcon.app/Contents/Resources/Kubai
	cp bin/NSIcon.icns bin/NSIcon.app/Contents/Resources/
	cp third_party/kubai-mygo/LICENSE third_party/kubai-mygo/licenses/*.txt bin/NSIcon.app/Contents/Resources/Kubai/
	cp packaging/Info.plist bin/NSIcon.app/Contents/
	cp bin/nsicon-gui bin/NSIcon.app/Contents/MacOS/
	codesign --force --sign - bin/NSIcon.app
	codesign --verify --strict bin/NSIcon.app
	touch bin/NSIcon.app

test:
	go test ./...
	go vet ./...
	cd cmd/nsicon-gui && go test ./... && go vet ./...
	cd third_party/kubai-mygo && go test ./... && go vet ./...
