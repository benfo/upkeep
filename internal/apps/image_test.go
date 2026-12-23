package apps

import "testing"

func TestImageLinePublishesPortsAndPassesOnlyTheAppsOwnEnvByName(t *testing.T) {
	app := App{
		Port: 3000, Image: &Image{Name: "upkeep-api", File: "Dockerfile.dev", Ports: []int{8080, 9090}},
		Terminal: []string{"PATH=x"}, Env: []string{"API_URL=own"},
		Modes: []Mode{{Name: "local", Env: []string{"API_URL=local", "KEY=secret"}}},
	}
	want := `docker build -t upkeep-api -f "Dockerfile.dev" . && docker run --rm --init --name upkeep-api` +
		` -p 127.0.0.1:3000:8080 -p 127.0.0.1:9090:9090 -e API_URL -e KEY upkeep-api`
	if got := app.ImageLine("local"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	app = App{Port: 3000, Image: &Image{Name: "x", File: "Dockerfile"}}
	if got, want := app.ImageLine(""), `docker build -t x -f "Dockerfile" . && docker run --rm --init --name x -p 127.0.0.1:3000:3000 x`; got != want {
		t.Errorf("a port set for a Dockerfile that exposes none: got %s", got)
	}
}
