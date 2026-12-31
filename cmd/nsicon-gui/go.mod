module nsicon/gui

go 1.27.3

require (
	github.com/egoist/mygo v1.0.0-beta.19
	github.com/kubai087/kubai-icons/packages/mygo v0.40.0
	nsicon v0.0.0
)

require (
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

replace nsicon => ../..

replace github.com/kubai087/kubai-icons/packages/mygo => ../../third_party/kubai-mygo
