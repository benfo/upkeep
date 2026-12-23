package ports

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"upkeep/internal/proc"
)

// Container is a Docker container publishing a port or running a compose service.
type Container struct{ ID, Name string }

// ContainerOwner is a container found without a port to go by, as a compose service that publishes none.
func ContainerOwner(container Container) *Owner {
	return &Owner{Docker: true, Container: &container}
}

// Owner is the process listening on a port.
type Owner struct {
	PID  int
	Name string
	// Docker marks Docker's port forwarder: stopping it would take Docker down, so the container has to be stopped instead.
	Docker bool
	// Container publishes the port, when Docker holds it and says which.
	Container *Container
}

// dockerProcesses forward a published container port rather than serve it themselves.
var dockerProcesses = regexp.MustCompile(`(?i)^(com\.docker\.\w+|docker-proxy|dockerd|vpnkit|wslrelay|Docker Desktop|rootlessport)(\.exe)?$`)

// NewOwner marks Docker's forwarders.
func NewOwner(pid int, name string) Owner {
	return Owner{PID: pid, Name: name, Docker: dockerProcesses.MatchString(name)}
}

// Stoppable reports whether upkeep can stop the owner: any process except a Docker forwarder with no known container.
func (o Owner) Stoppable() bool { return !o.Docker || o.Container != nil }

// Describe names the owner for messages: "dotnet.exe pid 1234" or "container db-1".
func (o Owner) Describe() string {
	switch {
	case o.Container != nil:
		return "container " + o.Container.Name
	case o.Docker:
		return fmt.Sprintf("a Docker container (via %s)", o.Name)
	default:
		return fmt.Sprintf("%s pid %d", o.Name, o.PID)
	}
}

// Label is the owner short enough for the service list: "dotnet 1234", "container db-1" or "in use".
func Label(o *Owner) string {
	switch {
	case o == nil:
		return "in use"
	case o.Docker && o.Container != nil:
		return "container " + o.Container.Name
	case o.Docker:
		return "container"
	default:
		return fmt.Sprintf("%s %d", strings.TrimSuffix(strings.TrimSuffix(o.Name, ".exe"), ".EXE"), o.PID)
	}
}

var (
	whitespace    = regexp.MustCompile(`\s+`)
	tasklistImage = regexp.MustCompile(`(?m)^"([^"]+)"`)
	lsofPID       = regexp.MustCompile(`(?m)^p(\d+)\r?$`)
	lsofCommand   = regexp.MustCompile(`(?m)^c(.+?)\r?$`)
	hostPort      = regexp.MustCompile(`:(\d+)->`)
)

// PIDsFromNetstat reads the pid listening on each wanted port from `netstat -ano -p TCP`, as Windows prints it.
func PIDsFromNetstat(output string, wanted []int) map[int]int {
	want := map[int]bool{}
	for _, p := range wanted {
		want[p] = true
	}
	pids := map[int]int{}
	for _, line := range strings.Split(output, "\n") {
		fields := whitespace.Split(strings.TrimSpace(line), -1)
		if len(fields) < 5 || fields[0] != "TCP" || fields[3] != "LISTENING" {
			continue
		}
		local := fields[1]
		port, err := strconv.Atoi(local[strings.LastIndex(local, ":")+1:])
		if err != nil || !want[port] {
			continue
		}
		if _, seen := pids[port]; !seen {
			pids[port], _ = strconv.Atoi(fields[4])
		}
	}
	return pids
}

// NameFromTasklist reads the image name from `tasklist /FO CSV /NH`: "dotnet.exe","1234",…
func NameFromTasklist(output string) (string, bool) {
	match := tasklistImage.FindStringSubmatch(output)
	if match == nil {
		return "", false
	}
	return match[1], true
}

// OwnerFromLsof reads the first process from `lsof -F pc`, whose lines are p<pid> then c<command>.
func OwnerFromLsof(output string) (Owner, bool) {
	pid, name := lsofPID.FindStringSubmatch(output), lsofCommand.FindStringSubmatch(output)
	if pid == nil || name == nil {
		return Owner{}, false
	}
	n, _ := strconv.Atoi(pid[1])
	return NewOwner(n, name[1]), true
}

// ContainersFromDockerPs maps each published host port to its container, from `docker ps` with ID, Names and Ports joined by tabs.
func ContainersFromDockerPs(output string) map[int]Container {
	byPort := map[int]Container{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(fields) < 2 || fields[0] == "" || fields[1] == "" {
			continue
		}
		ports := ""
		if len(fields) > 2 {
			ports = fields[2]
		}
		// "0.0.0.0:3000->3000/tcp, [::]:3000->3000/tcp, 80/tcp": the host port sits before the arrow.
		for _, match := range hostPort.FindAllStringSubmatch(ports, -1) {
			port, _ := strconv.Atoi(match[1])
			byPort[port] = Container{ID: fields[0], Name: fields[1]}
		}
	}
	return byPort
}

// ContainersFromComposePs maps each service to its container, from `docker compose ps --format json`.
// Compose prints one object per line; versions before 2.21 print them all in one array.
func ContainersFromComposePs(output string) map[string]Container {
	type row struct{ ID, Name, Service string }
	byService := map[string]Container{}
	decoder := json.NewDecoder(strings.NewReader(output))
	for {
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			return byService
		}
		var rows []row
		if json.Unmarshal(value, &rows) != nil {
			rows = make([]row, 1)
			_ = json.Unmarshal(value, &rows[0])
		}
		for _, r := range rows {
			// A scaled service has several containers; the first is enough to show it runs.
			if _, seen := byService[r.Service]; !seen && r.ID != "" && r.Service != "" {
				byService[r.Service] = Container{ID: r.ID, Name: r.Name}
			}
		}
	}
}

// ComposeContainers finds the running container of each service in a compose project, whoever started it.
// compose is the docker compose command up to its file, run in dir.
func ComposeContainers(compose []string, dir string) map[string]Container {
	command := exec.Command(compose[0], append(slices.Clone(compose[1:]), "ps", "--status", "running", "--format", "json")...)
	command.Dir = dir
	out, _ := command.Output()
	return ContainersFromComposePs(string(out))
}

// NamedContainers are the running containers by name.
func NamedContainers() map[string]Container {
	byName := map[string]Container{}
	for _, line := range strings.Split(output("docker", "ps", "--format", "{{.ID}}\t{{.Names}}"), "\n") {
		if id, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			byName[name] = Container{ID: id, Name: name}
		}
	}
	return byName
}

// FindOwners finds the process listening on each port. Ports nothing listens on, or that the platform's tools can't place, are left out.
func FindOwners(ports []int) map[int]*Owner {
	owners := map[int]*Owner{}
	if len(ports) == 0 {
		return owners
	}

	if runtime.GOOS == "windows" {
		pids := PIDsFromNetstat(output("netstat", "-ano", "-p", "TCP"), ports)
		names := map[int]string{}
		for _, pid := range pids {
			if _, done := names[pid]; done {
				continue
			}
			name, ok := NameFromTasklist(output("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/FO", "CSV", "/NH"))
			if !ok {
				name = "unknown"
			}
			names[pid] = name
		}
		for port, pid := range pids {
			owner := NewOwner(pid, names[pid])
			owners[port] = &owner
		}
	} else {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, port := range ports {
			wg.Go(func() {
				if owner, ok := OwnerFromLsof(output("lsof", "-nP", fmt.Sprintf("-iTCP:%d", port), "-sTCP:LISTEN", "-F", "pc")); ok {
					mu.Lock()
					owners[port] = &owner
					mu.Unlock()
				}
			})
		}
		wg.Wait()
	}

	if anyDocker(owners) {
		containers := ContainersFromDockerPs(output("docker", "ps", "--format", "{{.ID}}\t{{.Names}}\t{{.Ports}}"))
		for port, owner := range owners {
			if container, ok := containers[port]; ok && owner.Docker {
				owner.Container = &container
			}
		}
	}
	return owners
}

func anyDocker(owners map[int]*Owner) bool {
	for _, o := range owners {
		if o.Docker {
			return true
		}
	}
	return false
}

// StopContainer stops a container by id, returning why it couldn't.
func StopContainer(id string) error {
	out, err := exec.Command("docker", "stop", id).CombinedOutput()
	return commandError(err, out, "docker stop")
}

// StopProcess stops the process and anything it started.
func StopProcess(pid int) error { return proc.KillTree(pid) }

// Stop stops whatever holds the port: its container when Docker forwards it, otherwise the process.
func (o Owner) Stop() error {
	if o.Container != nil {
		return StopContainer(o.Container.ID)
	}
	return StopProcess(o.PID)
}

// output runs a command for its stdout, ignoring failures: a missing tool just means nothing found.
func output(name string, args ...string) string {
	command := exec.Command(name, args...)
	out, _ := command.Output()
	return string(out)
}

func commandError(err error, out []byte, name string) error {
	if err == nil {
		return nil
	}
	if text := strings.TrimSpace(string(out)); text != "" {
		return fmt.Errorf("%s", text)
	}
	return fmt.Errorf("%s: %w", name, err)
}
