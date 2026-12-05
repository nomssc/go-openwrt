<h3 align="center">
  <img src="assets/logo.webp" width="150"/><br/>
  go-openwrt
</h3>

<h6 align="center">
  <a href="#-prerequisites">Prerequisites</a>
  ·
  <a href="#-tools">Tools</a>
  ·
  <a href="#-contributions">Contributions</a>
</h6>

<h6 align="center">
  <a href="https://github.com/nomssc/go-openwrt/stargazers"><img src="https://img.shields.io/github/stars/nomssc/go-openwrt?colorA=5DD5EB&colorB=FCCE9C&style=for-the-badge"></a>
  <a href="https://github.com/nomssc/go-openwrt/releases/latest"><img src="https://img.shields.io/github/v/release/nomssc/go-openwrt?colorA=F1F1F3&colorB=37383F&style=for-the-badge"></a>
</h6>

&nbsp;

<p align="center">
  OpenWrt is configured and controlled through small command-line tools. Automating them from Go usually means hand-building command strings, quoting arguments for a remote shell, and parsing text output. It's easy to get wrong and tedious to repeat. This package wraps those tools in a typed, tested Go API. The library does not use cgo or libuci. It runs the real binaries on the device, so it behaves like the tools you already know. Each tool takes a connection that decides where commands run.
</p>

<p align="center">
  Learn more about each component below and try it yourself!
</p>

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Droplet.png" alt="Droplet" width="25" height="25" /> Prerequisites
 
- Go 1.27.4+.
- A router running under OpenWrt.

<details>
  <summary>Running on the box</summary>

  Your program must be compiled for the router's OS and architecture, for example `GOOS=linux GOARCH=mipsle` for many MIPS devices. Check your device's architecture before building.
  
</details>
 
<details>
  <summary>Running remotely</summary>

  - The `ssh` client must be installed on the machine running your program.
  - The device must be reachable at the address and port you give, with an SSH server enabled.
  - Key-based authentication must be set up. The library does not use passwords or interactive prompts, so the private key you pass must already be authorized on the device.
  
</details>
 
&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="25" height="25" /> Tools

**go-openwrt** currently provides two tools, each in its own package. You open a tool for a single target, such as a configuration or a service, and pass it a connection that decides whether it runs locally or over SSH.

#### UCI
 
Reads and writes OpenWrt's Unified Configuration Interface (the `uci` command). You can open a configuration such as `network` or `firewall`, then read it into structured sections and options, set values, manage list options, add or delete sections, and commit or revert changes.

</details>
 
<details>
  <summary>Methods</summary>

| Method | Description |
| ------ | ----------- |
| `Open(target, connection) *UCI` | Binds a UCI to one configuration, such as `network`. |
| `Close() error` | Releases the connection. |
| `ShowContext(ctx, path...) (Config, error)` | Returns the whole configuration, or one section, parsed into a `Config`. |
| `GetContext(ctx, path...) ([]string, error)` | Returns the values at a path. For a section, returns its type. |
| `SetContext(ctx, value, path...) error` | Sets an option, given as `section, option`. |
| `AddListContext(ctx, value, path...) error` | Appends a value to a list option. |
| `DeleteListContext(ctx, value, path...) error` | Removes a value from a list option. |
| `AddContext(ctx, type) (string, error)` | Creates an anonymous section and returns its generated name. |
| `DeleteContext(ctx, path...) error` | Deletes a section or an option. |
| `CommitContext(ctx, path...) error` | Writes pending changes to disk. |
| `RevertContext(ctx, path...) error` | Discards pending changes. |
  
</details>

Install the package:
```sh
go get github.com/nomssc/go-openwrt/uci
```

Then use it:
```go
package main
 
import (
	"context"
	"fmt"
	"log"
	"time"
 
	"github.com/nomssc/go-openwrt/uci"
)
 
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
 
	// Open the "network" configuration on a remote device over SSH.
	conn := uci.NewConnectionSSH("root", "192.168.1.1", 22, "/home/me/.ssh/id_ed25519")
	network := uci.Open("network", conn)
	defer network.Close()
 
	// Read the whole configuration.
	config, err := network.ShowContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
 
	if lan, ok := config.Section("lan"); ok {
		if proto, ok := lan.Option("proto"); ok {
			fmt.Println("lan proto:", proto.Value())
		}
	}
 
	// Change a value, then commit it.
	if err := network.SetContext(ctx, "static", "lan", "proto"); err != nil {
		log.Fatal(err)
	}
 
	if err := network.CommitContext(ctx); err != nil {
		log.Fatal(err)
	}
}
```
 
To run on the router itself, use `uci.NewConnectionDefault()` instead of the SSH connection.

#### Init.D
 
Controls services through their `/etc/init.d` scripts. An `InitD` value is bound to a single service and can start, stop, restart, enable, or disable it.

<details>
  <summary>Methods</summary>

| Method | Description |
| ------ | ----------- |
| `Open(target, connection) *InitD` | Binds an InitD to one service, such as `dnsmasq`. |
| `Close() error` | Releases the connection. |
| `StartContext(ctx) error` | Starts the service. |
| `StopContext(ctx) error` | Stops the service. |
| `RestartContext(ctx) error` | Restarts the service. |
| `EnableContext(ctx) error` | Enables the service to start on boot. |
| `DisableContext(ctx) error` | Stops the service from starting on boot. |
  
</details>

Install the package:
```sh
go get github.com/nomssc/go-openwrt/initd
```

Then use it:
```go
package main
 
import (
	"context"
	"log"
	"time"
 
	"github.com/nomssc/go-openwrt/initd"
)
 
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
 
	// Control the "dnsmasq" service on a remote device over SSH.
	conn := initd.NewConnectionSSH("root", "192.168.1.1", 22, "/home/me/.ssh/id_ed25519")
	dnsmasq := initd.Open("dnsmasq", conn)
	defer dnsmasq.Close()
 
	// Restart it, and make sure it starts on boot.
	if err := dnsmasq.RestartContext(ctx); err != nil {
		log.Fatal(err)
	}
 
	if err := dnsmasq.EnableContext(ctx); err != nil {
		log.Fatal(err)
	}
}
```
 
To run on the router itself, use `initd.NewConnectionDefault()` instead of the SSH connection.

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Hand%20gestures/Clapping%20Hands%20Light%20Skin%20Tone.png" alt="Clapping Hands Light Skin Tone" width="25" height="25" /> Contributions

Contributions are welcome, whether it's a bug report, an idea, a documentation fix, or a pull request.

- Found a bug or have an idea? Open an issue describing what you expected and what happened. If it involves a specific OpenWrt version or `uci` output, include it.
- Want to send code? For anything sizeable, please open an issue first so we can agree on the approach.

&nbsp;

<p align="center">
	Copyright &copy; 2026
</p>

<p align="center">
	<a href="LICENSE"><img src="https://img.shields.io/static/v1.svg?style=for-the-badge&label=License&message=MIT&logoColor=d9e0ee&colorA=F1F1F3&colorB=37383F"/></a>
</p>
