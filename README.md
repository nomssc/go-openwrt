<h3 align="center">
  	<img src="assets/logo.webp" width="150"/><br/>
  	go-openwrt
</h3>

<h6 align="center">
  	Interaction with OpenWrt made easier!
</h6>

<h6 align="center">
	<a href="#-where-it-came-from">Where it came from?</a> · <a href="#-before-we-begin">Before we begin...</a> · <a href="#-whats-inside">What’s inside?</a> · <a href="#-also">Also!</a> · <a href="#-also">Have an idea?</a> · <a href="#-thanks-to">Thanks to...</a>
</h6>

<h6 align="center">
	<a href="https://github.com/nomssc/go-openwrt/releases/latest"><img src="https://img.shields.io/github/v/release/nomssc/go-openwrt?colorA=F1F1F3&colorB=5DD5EC&style=for-the-badge"></a>
	<a href="LICENSE"><img src="https://img.shields.io/static/v1.svg?style=for-the-badge&label=License&message=MIT&logoColor=d9e0ee&colorA=F1F1F3&colorB=5DD5EC"/></a>
</h6>

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Wood.png" alt="Wood" width="25"/> Where it came from?

Have you ever tried writing a program that interacts with services on an OpenWrt-based router? If so, you know all too well how much preparation is required to ensure the code is testable, maintainable, and reusable...

After encountering this challenge while developing a package to interface with Passwall, I decided to create a wrapper for the utilities that come pre-installed on all OpenWrt devices. That is how this package came to life.

It’s a small project, but a very useful one! Give it a try yourself!

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/High%20Voltage.png" alt="High Voltage" width="25"/> Before we begin...

> [!IMPORTANT]<br>
> Naturally, you will need a router running OpenWrt with the necessary utilities pre-installed. But since you’ve found your way here, I assume that requirement is already met.

- Go 1.22+
 
&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Objects/Hammer%20and%20Wrench.png" alt="Hammer and Wrench" width="25"/> What’s inside?

> [!WARNING]<br>
> Packages are tested on OpenWrt 23.05. If you used it with earlier or later releases, please let me know!

At the moment, the package supports several utilities, all of which are listed below. Within each section, you will also find helpful usage examples!

Package [`uci`](https://pkg.go.dev/github.com/nomssc/go-openwrt/uci) reads and writes OpenWrt's [Unified Configuration Interface](https://openwrt.org/docs/guide-user/base-system/uci). One instance is bound to one configuration, such as `network` or `firewall`, and runs the UCI binary through a `Caller`, either locally or remotely. It support almost every command you'd send to UCI, while querying directly. Output from `show` and `get` is parsed into the `Config`, `Section`, and `Option` models, each with it's own useful methods for searching, sorting or acquiring entries and values.

```sh
go get github.com/nomssc/go-openwrt/uci
```
 
<details>
	<summary>Usage</summary>

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/nomssc/go-openwrt/uci"
)

func main() {
	ctx := context.Background()

	network := uci.New("network")
	defer network.Close()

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

	err := network.SetContext(ctx, "static", "lan", "proto")
	if err != nil {
		log.Fatal(err)
	}

	err := network.CommitContext(ctx, "lan")
	if err != nil {
		log.Fatal(err)
	}
}
```
  
</details>
 
Package [`initd`](https://pkg.go.dev/github.com/nomssc/go-openwrt/initd) controls services on an OpenWrt device through their [/etc/init.d scripts](https://openwrt.org/docs/techref/initscripts). One instance is bound to one configuration, such as `network` or `firewall`, and runs scripts through a `Caller`, either locally or remotely.

```sh
go get github.com/nomssc/go-openwrt/initd
```

<details>
	<summary>Usage</summary>

```go
package main

import (
	"context"
	"log"

	"github.com/nomssc/go-openwrt/initd"
)

func main() {
	ctx := context.Background()

	dnsmasq := initd.New("dnsmasq")
	defer dnsmasq.Close()

	err := dnsmasq.RestartContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	err := dnsmasq.EnableContext(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
```
  
</details>

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Travel%20and%20places/Satellite.png" alt="Satellite" width="25"/> Also!

Tools created to make this project possible are made public. Let's dive deeper.

[`rpc`](https://pkg.go.dev/github.com/nomssc/go-openwrt/tools/rpc) tool runs external commands locally or remotely and returns their trimmed output. It is the transport shared by packages, with `Default` for local execution and `SSH` for a persistent remote connection.

```sh
go get github.com/nomssc/go-openwrt/tools/rpc
```

[`validation`](https://pkg.go.dev/github.com/nomssc/go-openwrt/tools/validation) tool checks the identifiers used by OpenWrt's UCI and init.d interfaces. It checks are intentionally strict: every accepted value consists only of ASCII letters, digits, and underscores, so validated input is safe to pass to a shell.

```sh
go get github.com/nomssc/go-openwrt/tools/validation
```

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/Hand%20gestures/Clapping%20Hands%20Light%20Skin%20Tone.png" alt="Clapping Hands Light Skin Tone" width="25"/> Have an idea?

Contributions are welcome, whether it's a bug report, an idea, a documentation fix, or a pull request.

- Found a bug? Open an issue describing what you expected and what happened. If it involves a specific OpenWrt version or UCI output, include it.
- Want to send code? For anything sizeable, please open an issue first so we can agree on the approach.

&nbsp;

### <img src="https://raw.githubusercontent.com/Tarikul-Islam-Anik/Animated-Fluent-Emojis/master/Emojis/People/Man%20Zombie.png" alt="Man Zombie" width="25"/> Thanks to...

- [@nomssc](https://github.com/nomssc)

&nbsp;

<p align="center">
	Copyright &copy; 2026
</p>

&nbsp;
