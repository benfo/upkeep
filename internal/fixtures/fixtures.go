// Package fixtures builds apps for tests, and lets a test binary stand in for the services they run.
package fixtures

import (
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"devx/internal/apps"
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
	app := App(id, apps.Custom, ".devx.json")
	cwd, _ := os.Getwd()
	app.Cwd = cwd
	app.Command = []string{HelperLine(behaviour...)}
	return app
}

// HelperLine is the shell line that runs this test binary as a helper.
func HelperLine(behaviour ...string) string {
	return fmt.Sprintf(`"%s" %s %s`, os.Args[0], helperFlag, strings.Join(behaviour, " "))
}

const helperFlag = "devx-helper"

// RunHelper turns the process into a helper and exits when it was started as one; otherwise it returns.
// Behaviours: exit <code>, sleep, listen <port>, print <line>..., echo <word> (prints it and $PORT),
// stdin (exits 7 once its input ends).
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
	case "print":
		for _, line := range args {
			fmt.Println(line)
		}
	case "stdin":
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(7)
	case "echo":
		fmt.Println(args[0], os.Getenv("PORT"))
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
