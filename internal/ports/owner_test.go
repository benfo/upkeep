package ports

import (
	"bufio"
	"maps"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"upkeep/internal/fixtures"
)

func TestMain(m *testing.M) {
	fixtures.RunHelper()
	os.Exit(m.Run())
}

const netstat = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       2196
  TCP    127.0.0.1:5000         127.0.0.1:61234        ESTABLISHED     9999
  TCP    0.0.0.0:5000           0.0.0.0:0              LISTENING       4321
  TCP    [::]:5000              [::]:0                 LISTENING       4321
  TCP    [::1]:7071             [::]:0                 LISTENING       812
`

func TestReadsTheListeningPIDForEachPortFromNetstat(t *testing.T) {
	got := PIDsFromNetstat(strings.ReplaceAll(netstat, "\n", "\r\n"), []int{5000, 7071, 8080})
	if want := map[int]int{5000: 4321, 7071: 812}; !maps.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestReadsTheImageNameFromTasklist(t *testing.T) {
	if name, ok := NameFromTasklist("\"dotnet.exe\",\"4321\",\"Console\",\"1\",\"120,000 K\"\r\n"); !ok || name != "dotnet.exe" {
		t.Fatalf("got %q", name)
	}
	if _, ok := NameFromTasklist("INFO: No tasks are running which match the specified criteria."); ok {
		t.Fatal("found a name in the no-match message")
	}
}

func TestReadsThePIDAndCommandFromLsof(t *testing.T) {
	if owner, ok := OwnerFromLsof("p4321\ncnode\n"); !ok || owner.PID != 4321 || owner.Name != "node" {
		t.Fatalf("got %+v", owner)
	}
	if _, ok := OwnerFromLsof(""); ok {
		t.Fatal("found an owner in empty output")
	}
}

func TestMapsEachPublishedHostPortToItsContainer(t *testing.T) {
	ps := strings.Join([]string{
		"aaaa11112222\tweb-gateway-1\t127.0.0.1:15000->15000/tcp, 0.0.0.0:3000->3000/tcp, [::]:3000->3000/tcp",
		"bbbb33334444\tweb-worker-1\t80/tcp",
		"cccc55556666\tweb-db-1\t0.0.0.0:5433->5432/tcp, [::]:5433->5432/tcp",
		"",
	}, "\n")
	containers := ContainersFromDockerPs(ps)
	if containers[5433] != (Container{"cccc55556666", "web-db-1"}) || containers[3000] != (Container{"aaaa11112222", "web-gateway-1"}) {
		t.Fatalf("got %v", containers)
	}
	if _, ok := containers[5432]; ok {
		t.Fatal("container port taken as host port")
	}
	if _, ok := containers[80]; ok {
		t.Fatal("unpublished port mapped")
	}
}

func TestReadsEachRunningServicesContainerFromComposePs(t *testing.T) {
	lines := strings.Join([]string{
		`{"ID":"aaaa11112222","Name":"shop-worker-1","Service":"worker","State":"running","Publishers":null}`,
		`{"ID":"bbbb33334444","Name":"shop-worker-2","Service":"worker","State":"running","Publishers":null}`,
		`{"ID":"cccc55556666","Name":"shop-db-1","Service":"db","State":"running","Publishers":[{"PublishedPort":5433}]}`,
		"",
	}, "\r\n")
	array := `[{"ID":"aaaa11112222","Name":"shop-worker-1","Service":"worker"},{"ID":"cccc55556666","Name":"shop-db-1","Service":"db"}]`
	want := map[string]Container{"worker": {"aaaa11112222", "shop-worker-1"}, "db": {"cccc55556666", "shop-db-1"}}
	for shape, output := range map[string]string{"one object per line": lines, "one array": array} {
		if got := ContainersFromComposePs(output); !maps.Equal(got, want) {
			t.Errorf("%s: got %v", shape, got)
		}
	}
	for _, output := range []string{"", "no configuration file provided: not found"} {
		if got := ContainersFromComposePs(output); len(got) != 0 {
			t.Errorf("%q: got %v", output, got)
		}
	}
}

func TestMarksDockersPortForwarders(t *testing.T) {
	for name, docker := range map[string]bool{"com.docker.backend.exe": true, "wslrelay.exe": true, "docker-proxy": true, "dotnet.exe": false} {
		if NewOwner(1, name).Docker != docker {
			t.Errorf("%s: want docker %v", name, docker)
		}
	}
}

func TestFindsARealListenerAndStopsIt(t *testing.T) {
	port := fixtures.FreePort()
	child := exec.Command(os.Args[0], "upkeep-helper", "listen", strconv.Itoa(port))
	stdout, _ := child.StdoutPipe()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer child.Process.Kill()
	bufio.NewReader(stdout).ReadString('\n')

	owner := FindOwners([]int{port})[port]
	if owner == nil || owner.PID != child.Process.Pid || owner.Name == "" {
		t.Fatalf("got %+v, want pid %d", owner, child.Process.Pid)
	}
	if err := owner.Stop(); err != nil {
		t.Fatal(err)
	}
	child.Wait()
	deadline := time.Now().Add(5 * time.Second)
	for IsOpen(port) && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if IsOpen(port) {
		t.Fatal("port still open")
	}
}
