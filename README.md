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
	<a href="https://github.com/nomssc/go-openwrt/actions/workflows/ci.yaml"><img src="https://img.shields.io/github/actions/workflow/status/nomssc/go-openwrt/ci.yaml?branch=main&label=tests&colorA=FBCC9B&colorB=5BD6EC&style=for-the-badge"></a>
</h6>

<h6 align="center">
	<a href="LICENSE"><img src="https://img.shields.io/static/v1.svg?style=for-the-badge&label=License&message=MIT&logoColor=d9e0ee&colorA=F1F1F3&colorB=37383F"/></a>
</h6>

&nbsp;

<p align="center">
  OpenWrt is configured and controlled through small command-line tools. Automating them from Go usually means hand-building command strings, quoting arguments for a remote shell, and parsing text output. It's easy to get wrong and tedious to repeat. This package wraps those tools in a typed, tested Go API. The library does not use cgo or libuci. It runs the real binaries on the device, so it behaves like the tools you already know. Each tool takes a connection that decides where commands run.
</p>

<p align="center">
  Try it yourself!
</p>

&nbsp;

---

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Droplet.png" alt="Droplet" width="20"/> Prerequisites
 
- Go 1.27.4+.
- A router running under OpenWrt.

<details>
  <summary>On The Box</summary>

  Your program must be compiled for the router's OS and architecture, for example `GOOS=linux GOARCH=mipsle` for many MIPS devices. Check your device's architecture before building.
  
</details>
 
<details>
  <summary>Remote</summary>

  - The `ssh` client must be installed on the machine running your program.
  - The device must be reachable at the address and port you give, with an SSH server enabled.
  - Key-based authentication must be set up. The library does not use passwords or interactive prompts, so the private key you pass must already be authorized on the device.
  
</details>
 
&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="20"/> Tools

**go-openwrt** currently provides two tools, each in its own package. Find out more about each below!

#### [UCI](https://pkg.go.dev/github.com/nomssc/go-openwrt/uci)
 
Package **uci** reads and writes OpenWrt's [Unified Configuration Interface](https://openwrt.org/docs/guide-user/base-system/uci). A `UCI` value is bound to one configuration, such as `network` or `firewall`, and runs the UCI binary through a `Connector`, either locally or over SSH. Output from `show` and get is parsed into the `Config`, `Section`, and `Option` models.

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
 
	lan, ok := config.Section("lan")
	if ok {
		proto, ok := lan.Option("proto")
		if ok {
			fmt.Println("lan proto:", proto.Value())
		}
	}
 
	// Change a value, then commit it.
	err = network.SetContext(ctx, "static", "lan", "proto")
	if err != nil {
		log.Fatal(err)
	}
 
	err = network.CommitContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
```

#### [Init.D](https://pkg.go.dev/github.com/nomssc/go-openwrt/initd)
 
Package **initd** controls services on an OpenWrt device through their [/etc/init.d scripts](https://openwrt.org/docs/techref/initscripts). An `InitD` value is bound to a single service and exposes the `start`, `stop`, `restart`, `enable`, and `disable` action.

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
	err := dnsmasq.RestartContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
 
	err = dnsmasq.EnableContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
```

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Hand%20gestures/Clapping%20Hands%20Light%20Skin%20Tone.png" alt="Clapping Hands Light Skin Tone" width="20"/> Contributions

Contributions are welcome, whether it's a bug report, an idea, a documentation fix, or a pull request.

- Found a bug or have an idea? Open an issue describing what you expected and what happened. If it involves a specific OpenWrt version or UCI output, include it.
- Want to send code? For anything sizeable, please open an issue first so we can agree on the approach.


&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/People/Man%20Zombie.png" alt="Man Zombie" width="20"/> Author

[@nomssc](https://github.com/nomssc)

&nbsp;

---

&nbsp;

<p align="center">
	Copyright &copy; 2026
</p>

&nbsp;
