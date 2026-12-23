// Package fixtures builds apps for tests, and lets a test binary stand in for the services they run.
package fixtures

import (
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"upkeep/internal/apps"
)

// App is an app as discovery would produce it; only id, kind and source vary between tests.
func App(id string, kind apps.Kind, source string) apps.App {
	name := id[strings.LastIndex(id, ":")+1:]
	name = name[strings.LastIndex(name, "/")+1:]
	return apps.App{ID: id, Kind: kind, Name: name, Source: source, Cwd: ".", Command: []string{"true"}}
}

// Script is a custom app whose shell command runs this test binary as a helper doing `behaviour`.
// The package's TestMain must call RunHelper for it to work.
func Script(id string, behaviour ...string) apps.App {
	app := App(id, apps.Custom, ".upkeep.json")
	cwd, _ := os.Getwd()
	app.Cwd = cwd
	app.Command = []string{HelperLine(behaviour...)}
	return app
}

// Program is a Node app that runs this test binary as a helper directly, not through a shell.
func Program(id string, behaviour ...string) apps.App {
	app := App(id, apps.Node, "package.json")
	cwd, _ := os.Getwd()
	app.Cwd = cwd
	app.Command = append([]string{os.Args[0], helperFlag}, behaviour...)
	return app
}

// ComposeService is a compose service whose docker compose is this test binary, recording what it's asked in the file.
func ComposeService(name, record string) apps.App {
	app := Program("compose:"+name, "compose", record, "up", "-d", name)
	app.Kind = apps.Compose
	return app
}

// HelperLine is the shell line that runs this test binary as a helper.
func HelperLine(behaviour ...string) string {
	return fmt.Sprintf(`"%s" %s %s`, os.Args[0], helperFlag, strings.Join(behaviour, " "))
}

const helperFlag = "upkeep-helper"

// RunHelper turns the process into a helper and exits when it was started as one; otherwise it returns.
// Behaviours: exit <code>, sleep, listen <port>, print <line>..., echo <word> (prints it and $PORT),
// env <name> (prints that variable), stdin (exits 7 once its input ends), vite <port> (prints a coloured ready line like Vite),
// compose <file> <args>... (writes its args to the file as docker compose would be given them; logs runs until stopped,
// up fails when it names "bad", and takes a while when it names "slow"),
// tick (prints "tick <n>" many times a second until stopped).
func RunHelper() {
	if len(os.Args) < 3 || os.Args[1] != helperFlag {
		return
	}
	args := os.Args[3:]
	switch os.Args[2] {
	case "exit":
		code, _ := strconv.Atoi(args[0])
		os.Exit(code)
	case "sleep":
		time.Sleep(time.Hour)
	case "listen":
		listener, err := net.Listen("tcp", "127.0.0.1:"+args[0])
		if err != nil {
			os.Exit(2)
		}
		fmt.Println("up")
		for {
			if conn, err := listener.Accept(); err == nil {
				conn.Close()
			}
		}
	case "compose":
		record, _ := os.OpenFile(args[0], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		fmt.Fprintln(record, strings.Join(args[1:], " "))
		record.Close()
		switch {
		case args[1] == "logs":
			time.Sleep(time.Hour)
		case args[1] == "up" && slices.Contains(args, "bad"):
			fmt.Println("no such image")
			os.Exit(1)
		case args[1] == "up" && slices.Contains(args, "slow"):
			time.Sleep(time.Minute)
		}
	case "tick":
		for n := 0; ; n++ {
			fmt.Println("tick", n)
			time.Sleep(10 * time.Millisecond)
		}
	case "print":
		for _, line := range args {
			fmt.Println(line)
		}
	case "stdin":
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(7)
	case "vite":
		// Vite's ready line as it prints it on Windows, where it colours output even into a pipe:
		// the port is bold, so colour codes sit between "localhost:" and the number.
		fmt.Println("  \x1b[32m➜\x1b[39m  \x1b[1mLocal\x1b[22m:   \x1b[36mhttp://localhost:\x1b[1m" + args[0] + "\x1b[22m/\x1b[39m")
	case "echo":
		fmt.Println(args[0], os.Getenv("PORT"))
	case "env":
		fmt.Println(os.Getenv(args[0]))
	}
	os.Exit(0)
}

// FreePort is a port nothing listens on, for now.
func FreePort() int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}
