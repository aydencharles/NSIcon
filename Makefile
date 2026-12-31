.PHONY: all cli gui mac test
all: cli gui

cli:
	mkdir -p bin
	go build -o bin/nsicon ./cmd/nsicon

gui:
	mkdir -p bin
	cd cmd/nsicon-gui && go build -o ../../bin/nsicon-gui .

mac: gui
	mkdir -p bin/NSIcon.app/Contents/MacOS bin/NSIcon.app/Contents/Resources/Kubai
	cp third_party/kubai-mygo/LICENSE third_party/kubai-mygo/licenses/*.txt bin/NSIcon.app/Contents/Resources/Kubai/
	cp packaging/Info.plist bin/NSIcon.app/Contents/
	cp bin/nsicon-gui bin/NSIcon.app/Contents/MacOS/
	codesign --force --sign - bin/NSIcon.app
	codesign --verify --strict bin/NSIcon.app

test:
	go test ./...
	go vet ./...
	cd cmd/nsicon-gui && go test ./... && go vet ./...
	cd third_party/kubai-mygo && go test ./... && go vet ./...
