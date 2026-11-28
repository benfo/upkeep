package discovery

import (
	"bytes"
	"encoding/json"
)

type profile struct {
	name           string
	CommandName    string `json:"commandName"`
	ApplicationURL string `json:"applicationUrl"`
}

// orderedProfiles keeps launchSettings.json's profiles in file order, since the first suitable one wins.
type orderedProfiles []profile

func (o *orderedProfiles) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if open, err := decoder.Token(); err != nil || open != json.Delim('{') {
		return err
	}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return err
		}
		var p profile
		if err := decoder.Decode(&p); err != nil {
			return err
		}
		p.name = key.(string)
		*o = append(*o, p)
	}
	return nil
}
